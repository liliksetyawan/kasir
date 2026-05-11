import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';

import { api } from '../../lib/api';
import type { RootState } from '../../app/store';

export interface CashSession {
  id: string;
  terminal_id: string;
  opened_by: string;
  opened_at: string;
  opening_float: string;
  closed_at?: string;
  counted_cash?: string;
  expected_cash?: string;
  variance?: string;
}

export interface ZReport {
  session: CashSession;
  cash_in: string;
  cash_out: string;
  expected_cash: string;
  counted_cash: string;
  variance: string;
}

interface State {
  current: CashSession | null;
  terminalId: string;
  zReport: ZReport | null;
  loading: boolean;
  error: string | null;
}

const TERMINAL_KEY = 'kasir.terminal';
function loadTerminal(): string {
  return localStorage.getItem(TERMINAL_KEY) || 'T-01';
}

const initialState: State = {
  current: null,
  terminalId: loadTerminal(),
  zReport: null,
  loading: false,
  error: null,
};

export const openSession = createAsyncThunk<CashSession, { terminalId: string; openingFloat: string }>(
  'session/open',
  async (req) => api<CashSession>('/sessions', {
    method: 'POST',
    body: { terminal_id: req.terminalId, opening_float: req.openingFloat },
  })
);

export const closeSession = createAsyncThunk<ZReport, { id: string; countedCash: string }>(
  'session/close',
  async (req) => api<ZReport>(`/sessions/${req.id}/close`, {
    method: 'POST',
    body: { counted_cash: req.countedCash },
  })
);

const slice = createSlice({
  name: 'session',
  initialState,
  reducers: {
    setTerminal(state, action: { payload: string }) {
      state.terminalId = action.payload;
      localStorage.setItem(TERMINAL_KEY, action.payload);
    },
    setCurrent(state, action: { payload: CashSession | null }) {
      state.current = action.payload;
    },
  },
  extraReducers: (b) => {
    b.addCase(openSession.pending, (s) => {
      s.loading = true;
      s.error = null;
    });
    b.addCase(openSession.fulfilled, (s, a) => {
      s.loading = false;
      s.current = a.payload;
    });
    b.addCase(openSession.rejected, (s, a) => {
      s.loading = false;
      s.error = a.error.message || 'failed to open session';
    });
    b.addCase(closeSession.fulfilled, (s, a) => {
      s.zReport = a.payload;
      s.current = null;
    });
  },
});

export const { setTerminal, setCurrent } = slice.actions;
export const selectSession = (s: RootState) => s.session;
export default slice.reducer;
