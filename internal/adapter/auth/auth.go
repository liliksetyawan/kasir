package auth

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/liliksetyawan/kasir/internal/domain"
)

var (
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrInvalidToken       = errors.New("auth: invalid token")
)

type Claims struct {
	Subject   string   `json:"sub"`
	Issuer    string   `json:"iss"`
	Audience  []string `json:"aud"`
	Roles     []string `json:"roles"`
	ClientID  string   `json:"client_id,omitempty"`
	TokenID   string   `json:"jti"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
}

func (c *Claims) HasRole(role domain.Role) bool {
	want := string(role)
	for _, got := range c.Roles {
		if got == want {
			return true
		}
	}
	return false
}

func (c *Claims) PrimaryRole() domain.Role {
	if c.HasRole(domain.RoleManager) {
		return domain.RoleManager
	}
	if c.HasRole(domain.RoleCashier) {
		return domain.RoleCashier
	}
	return ""
}

type User struct {
	ID    string   `json:"id"`
	Email string   `json:"email"`
	Roles []string `json:"roles"`
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	User         User
	Claims       Claims
}

type Client struct {
	baseURL  *url.URL
	http     *http.Client
	issuer   string
	audience []string
	cacheTTL time.Duration

	mu        sync.RWMutex
	keys      map[string]ed25519.PublicKey
	fetchedAt time.Time
}

func NewClient(baseURL, issuer string, audience []string, cacheTTL time.Duration) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse auth base url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("auth base url must include scheme and host")
	}
	if cacheTTL <= 0 {
		cacheTTL = 5 * time.Minute
	}
	return &Client{
		baseURL:  u,
		http:     &http.Client{Timeout: 5 * time.Second},
		issuer:   issuer,
		audience: append([]string(nil), audience...),
		cacheTTL: cacheTTL,
		keys:     map[string]ed25519.PublicKey{},
	}, nil
}

func (c *Client) Login(ctx context.Context, email, password, totpCode string) (*LoginResult, error) {
	body := map[string]string{
		"email":    email,
		"password": password,
	}
	if strings.TrimSpace(totpCode) != "" {
		body["totp_code"] = totpCode
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint("/v1/auth/login"), bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth login: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized {
		return nil, ErrInvalidCredentials
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("auth login: status %d", res.StatusCode)
	}

	var out struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		User         User   `json:"user"`
		Claims       Claims `json:"claims"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode auth login: %w", err)
	}
	if out.AccessToken == "" {
		return nil, fmt.Errorf("auth login: missing access token")
	}
	expiresAt := time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	if out.Claims.ExpiresAt > 0 {
		expiresAt = time.Unix(out.Claims.ExpiresAt, 0)
	}
	return &LoginResult{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresAt:    expiresAt,
		User:         out.User,
		Claims:       out.Claims,
	}, nil
}

func (c *Client) Verify(ctx context.Context, raw string) (*Claims, error) {
	claims, kid, signingInput, sig, err := parseToken(raw)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if err := c.verifyClaims(claims); err != nil {
		return nil, ErrInvalidToken
	}
	key, ok := c.cachedKey(kid)
	if !ok {
		if err := c.refreshJWKS(ctx, true); err != nil {
			return nil, ErrInvalidToken
		}
		key, ok = c.cachedKey(kid)
	} else if c.cacheExpired() {
		_ = c.refreshJWKS(ctx, false)
		key, ok = c.cachedKey(kid)
	}
	if !ok {
		if err := c.refreshJWKS(ctx, true); err != nil {
			return nil, ErrInvalidToken
		}
		key, ok = c.cachedKey(kid)
	}
	if !ok || !ed25519.Verify(key, []byte(signingInput), sig) {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (c *Client) endpoint(path string) string {
	u := *c.baseURL
	u.Path = strings.TrimRight(u.Path, "/") + path
	return u.String()
}

func (c *Client) cachedKey(kid string) (ed25519.PublicKey, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key, ok := c.keys[kid]
	return key, ok
}

func (c *Client) cacheExpired() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return time.Since(c.fetchedAt) > c.cacheTTL
}

func (c *Client) refreshJWKS(ctx context.Context, force bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !force && time.Since(c.fetchedAt) <= c.cacheTTL && len(c.keys) > 0 {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint("/.well-known/jwks.json"), nil)
	if err != nil {
		return err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("jwks status %d", res.StatusCode)
	}

	var jwks struct {
		Keys []struct {
			KeyType string `json:"kty"`
			KeyID   string `json:"kid"`
			Alg     string `json:"alg"`
			Curve   string `json:"crv"`
			X       string `json:"x"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(res.Body).Decode(&jwks); err != nil {
		return err
	}
	keys := make(map[string]ed25519.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		if k.KeyType != "OKP" || k.Alg != "EdDSA" || k.Curve != "Ed25519" || k.KeyID == "" {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			continue
		}
		keys[k.KeyID] = ed25519.PublicKey(raw)
	}
	if len(keys) == 0 {
		return fmt.Errorf("jwks has no usable ed25519 keys")
	}
	c.keys = keys
	c.fetchedAt = time.Now()
	return nil
}

func parseToken(raw string) (*Claims, string, string, []byte, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, "", "", nil, ErrInvalidToken
	}
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, "", "", nil, err
	}
	var header struct {
		Algorithm string `json:"alg"`
		KeyID     string `json:"kid"`
	}
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return nil, "", "", nil, err
	}
	if header.Algorithm != "EdDSA" || header.KeyID == "" {
		return nil, "", "", nil, ErrInvalidToken
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, "", "", nil, err
	}
	var claims Claims
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return nil, "", "", nil, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, "", "", nil, err
	}
	return &claims, header.KeyID, parts[0] + "." + parts[1], sig, nil
}

func (c *Client) verifyClaims(claims *Claims) error {
	if claims.Subject == "" || claims.Issuer != c.issuer || claims.ExpiresAt <= time.Now().Unix() {
		return ErrInvalidToken
	}
	if len(c.audience) == 0 {
		return nil
	}
	allowed := map[string]struct{}{}
	for _, aud := range c.audience {
		allowed[aud] = struct{}{}
	}
	for _, aud := range claims.Audience {
		if _, ok := allowed[aud]; ok {
			return nil
		}
	}
	return ErrInvalidToken
}
