import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';

import { api } from '../../lib/api';
import type { RootState } from '../../app/store';

export interface Product {
  id: string;
  sku: string;
  name: string;
  category_id?: string;
  unit_price: string;
  stock: number;
  version: number;
}

interface State {
  items: Product[];
  loading: boolean;
  error: string | null;
}

const initialState: State = { items: [], loading: false, error: null };

export const fetchProducts = createAsyncThunk('products/fetch', async () => {
  return api<Product[]>('/products');
});

const slice = createSlice({
  name: 'products',
  initialState,
  reducers: {},
  extraReducers: (b) => {
    b.addCase(fetchProducts.pending, (s) => {
      s.loading = true;
      s.error = null;
    });
    b.addCase(fetchProducts.fulfilled, (s, a) => {
      s.items = a.payload ?? [];
      s.loading = false;
    });
    b.addCase(fetchProducts.rejected, (s, a) => {
      s.loading = false;
      s.error = a.error.message || 'failed to load products';
    });
  },
});

export const selectProducts = (s: RootState) => s.products;
export default slice.reducer;
