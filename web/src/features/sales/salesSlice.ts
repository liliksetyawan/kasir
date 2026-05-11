import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';

import { api } from '../../lib/api';
import type { RootState } from '../../app/store';

export type SaleStatus = 'OPEN' | 'COMPLETED' | 'VOIDED' | 'REFUNDED';

export interface SalePayment {
  id: string;
  method: 'cash' | 'card' | 'qris' | 'ewallet';
  amount: string;
  reference?: string;
  created_at: string;
}

export interface SaleLine {
  id: string;
  product_id: string;
  sku: string;
  name: string;
  qty: number;
  unit_price: string;
  discount: string;
  tax: string;
  line_total: string;
}

export interface Sale {
  id: string;
  terminal_id: string;
  cashier_id: string;
  cash_session_id?: string;
  original_sale_id?: string;
  status: SaleStatus;
  subtotal: string;
  discount: string;
  tax: string;
  total: string;
  paid: string;
  change: string;
  lines: SaleLine[];
  payments: SalePayment[];
  created_at: string;
  completed_at?: string;
}

export interface CreateSaleRequest {
  terminal_id: string;
  cash_session_id?: string;
  lines: { product_id: string; qty: number }[];
  payments: { method: string; amount: string; reference?: string }[];
  idempotencyKey?: string;
}

interface State {
  recent: Sale[];
  current: Sale | null;
  submitting: boolean;
  error: string | null;
}

const initialState: State = { recent: [], current: null, submitting: false, error: null };

export const fetchSales = createAsyncThunk('sales/fetch', async (sessionID: string | null) => {
  const q = sessionID ? `?session_id=${encodeURIComponent(sessionID)}` : '';
  return api<Sale[]>('/sales' + q);
});

export const createSale = createAsyncThunk<Sale, CreateSaleRequest>(
  'sales/create',
  async (req) => {
    const { idempotencyKey, ...body } = req;
    return api<Sale>('/sales', { method: 'POST', body, idempotencyKey });
  }
);

export const refundSale = createAsyncThunk<Sale, string>(
  'sales/refund',
  async (id) => api<Sale>(`/sales/${id}/refund`, { method: 'POST' })
);

const slice = createSlice({
  name: 'sales',
  initialState,
  reducers: {
    livePush(state, action: { payload: Sale }) {
      // Prepend a sale that arrived via WS; dedupe by id.
      if (state.recent.some((s) => s.id === action.payload.id)) return;
      state.recent.unshift(action.payload);
      if (state.recent.length > 50) state.recent.length = 50;
    },
    clearCurrent(state) {
      state.current = null;
    },
  },
  extraReducers: (b) => {
    b.addCase(fetchSales.fulfilled, (s, a) => {
      s.recent = a.payload ?? [];
    });
    b.addCase(createSale.pending, (s) => {
      s.submitting = true;
      s.error = null;
    });
    b.addCase(createSale.fulfilled, (s, a) => {
      s.submitting = false;
      s.current = a.payload;
      s.recent.unshift(a.payload);
      if (s.recent.length > 50) s.recent.length = 50;
    });
    b.addCase(createSale.rejected, (s, a) => {
      s.submitting = false;
      s.error = a.error.message || 'sale failed';
    });
    b.addCase(refundSale.fulfilled, (s, a) => {
      s.recent.unshift(a.payload);
    });
  },
});

export const { livePush, clearCurrent } = slice.actions;
export const selectSales = (s: RootState) => s.sales;
export default slice.reducer;
