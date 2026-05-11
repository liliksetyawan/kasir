import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import Decimal from 'decimal.js';

import type { RootState } from '../../app/store';
import type { Product } from '../products/productsSlice';

export interface CartLine {
  productId: string;
  sku: string;
  name: string;
  qty: number;
  unitPrice: string; // stored as string to preserve decimal precision through Redux
}

interface State {
  lines: CartLine[];
}

const initialState: State = { lines: [] };

const slice = createSlice({
  name: 'cart',
  initialState,
  reducers: {
    addProduct(state, action: PayloadAction<Product>) {
      const p = action.payload;
      const existing = state.lines.find((l) => l.productId === p.id);
      if (existing) {
        existing.qty += 1;
        return;
      }
      state.lines.push({
        productId: p.id,
        sku: p.sku,
        name: p.name,
        qty: 1,
        unitPrice: p.unit_price,
      });
    },
    setQty(state, action: PayloadAction<{ productId: string; qty: number }>) {
      const line = state.lines.find((l) => l.productId === action.payload.productId);
      if (!line) return;
      if (action.payload.qty <= 0) {
        state.lines = state.lines.filter((l) => l.productId !== action.payload.productId);
        return;
      }
      line.qty = action.payload.qty;
    },
    remove(state, action: PayloadAction<string>) {
      state.lines = state.lines.filter((l) => l.productId !== action.payload);
    },
    clear(state) {
      state.lines = [];
    },
  },
});

export const { addProduct, setQty, remove, clear } = slice.actions;

// Selectors do all the math in Decimal so the cashier UI displays the
// same subtotal the server will compute.
export const selectCart = (s: RootState) => s.cart;

export function selectSubtotal(s: RootState): string {
  return s.cart.lines
    .reduce((sum, l) => sum.add(new Decimal(l.unitPrice).mul(l.qty)), new Decimal(0))
    .toFixed(2);
}

export default slice.reducer;
