// Thin fetch wrapper. Adds the bearer token, parses JSON, and surfaces
// non-2xx as thrown ApiError so call sites can use try/catch instead
// of checking .ok everywhere.

const STORAGE_KEY = 'kasir.token';

export class ApiError extends Error {
  status: number;
  constructor(status: number, msg: string) {
    super(msg);
    this.status = status;
  }
}

export function getToken(): string | null {
  return localStorage.getItem(STORAGE_KEY);
}

export function setToken(t: string | null) {
  if (t) localStorage.setItem(STORAGE_KEY, t);
  else localStorage.removeItem(STORAGE_KEY);
}

export interface ApiInit extends Omit<RequestInit, 'body'> {
  body?: unknown;
  idempotencyKey?: string;
}

export async function api<T>(path: string, init: ApiInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string> | undefined),
  };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  if (init.idempotencyKey) headers['Idempotency-Key'] = init.idempotencyKey;

  const res = await fetch(`/api${path}`, {
    ...init,
    headers,
    body: init.body !== undefined ? JSON.stringify(init.body) : undefined,
  });

  const text = await res.text();
  const parsed = text ? safeJSON(text) : null;
  if (!res.ok) {
    let msg = `${res.status} ${res.statusText}`;
    if (parsed && typeof parsed === 'object' && parsed !== null) {
      const e = (parsed as { error?: unknown }).error;
      if (typeof e === 'string') msg = e;
    }
    throw new ApiError(res.status, msg);
  }
  return parsed as T;
}

function safeJSON(s: string): unknown {
  try {
    return JSON.parse(s);
  } catch {
    return null;
  }
}
