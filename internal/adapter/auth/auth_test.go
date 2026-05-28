package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVerifyFetchesJWKSAndValidatesClaims(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	kid := "test-key"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/jwks.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "OKP",
				"use": "sig",
				"kid": kid,
				"alg": "EdDSA",
				"crv": "Ed25519",
				"x":   base64.RawURLEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)),
			}},
		})
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "auth-service", []string{"kasir"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token := signTestToken(t, kid, priv, Claims{
		Subject:   "user-1",
		Issuer:    "auth-service",
		Audience:  []string{"kasir"},
		Roles:     []string{"cashier"},
		TokenID:   "token-1",
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(time.Minute).Unix(),
	})

	claims, err := client.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.Subject != "user-1" || !claims.HasRole("cashier") {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestVerifyRejectsWrongAudience(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient("http://auth.example", "auth-service", []string{"kasir"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	client.keys["test-key"] = priv.Public().(ed25519.PublicKey)
	client.fetchedAt = time.Now()

	token := signTestToken(t, "test-key", priv, Claims{
		Subject:   "user-1",
		Issuer:    "auth-service",
		Audience:  []string{"other-service"},
		Roles:     []string{"cashier"},
		TokenID:   "token-1",
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(time.Minute).Unix(),
	})

	if _, err := client.Verify(context.Background(), token); err == nil {
		t.Fatal("expected invalid token")
	}
}

func signTestToken(t *testing.T, kid string, priv ed25519.PrivateKey, claims Claims) string {
	t.Helper()
	header := map[string]string{"typ": "JWT", "alg": "EdDSA", "kid": kid}
	h, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	p, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(p)
	sig := ed25519.Sign(priv, []byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}
