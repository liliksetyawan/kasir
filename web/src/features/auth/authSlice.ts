import { createAsyncThunk, createSlice, PayloadAction } from '@reduxjs/toolkit';

import { api, getToken, setToken } from '../../lib/api';
import type { RootState } from '../../app/store';

export type Role = 'cashier' | 'manager';

export interface User {
  id: string;
  username: string;
  role: Role;
}

interface AuthState {
  token: string | null;
  user: User | null;
  loading: boolean;
  error: string | null;
}

const initialState: AuthState = { token: null, user: null, loading: false, error: null };

interface LoginResp {
  token: string;
  expires_at: string;
  user: User;
}

export const login = createAsyncThunk<LoginResp, { email: string; password: string; totp_code?: string }>(
  'auth/login',
  async (creds) => api<LoginResp>('/auth/login', { method: 'POST', body: creds })
);

// hydrate restores token + user identity by calling /auth/me after a
// reload. If the saved token has expired, we silently log out — better
// UX than leaving an inconsistent state in Redux.
export const hydrate = createAsyncThunk('auth/hydrate', async () => {
  const t = getToken();
  if (!t) return null;
  try {
    const u = await api<User>('/auth/me');
    return { token: t, user: u };
  } catch {
    setToken(null);
    return null;
  }
});

const slice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    logout(state) {
      setToken(null);
      state.token = null;
      state.user = null;
    },
  },
  extraReducers: (b) => {
    b.addCase(login.pending, (s) => {
      s.loading = true;
      s.error = null;
    });
    b.addCase(login.fulfilled, (s, a: PayloadAction<LoginResp>) => {
      s.token = a.payload.token;
      s.user = a.payload.user;
      s.loading = false;
      setToken(a.payload.token);
    });
    b.addCase(login.rejected, (s, a) => {
      s.loading = false;
      s.error = a.error.message || 'login failed';
    });
    b.addCase(hydrate.fulfilled, (s, a) => {
      if (a.payload) {
        s.token = a.payload.token;
        s.user = a.payload.user;
      }
    });
  },
});

export const { logout } = slice.actions;
export const selectAuth = (s: RootState) => s.auth;
export default slice.reducer;
