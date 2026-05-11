import Dexie, { Table } from 'dexie';

import type { CreateSaleRequest, Sale } from '../features/sales/salesSlice';
import type { Product } from '../features/products/productsSlice';

// OutboxEntry queues a sale POST that couldn't reach the server.
// Status transitions: pending → flushing → (cleared on success) or
// pending again if the flush attempt failed.
export interface OutboxEntry {
  id: string;
  request: CreateSaleRequest;
  createdAt: number;
  attempts: number;
  lastError?: string;
}

class KasirDB extends Dexie {
  outbox!: Table<OutboxEntry, string>;
  products!: Table<Product, string>;
  sales!: Table<Sale, string>;

  constructor() {
    super('kasir');
    this.version(1).stores({
      outbox: 'id, createdAt',
      products: 'id, sku',
      sales: 'id, created_at, terminal_id',
    });
  }
}

export const db = new KasirDB();
