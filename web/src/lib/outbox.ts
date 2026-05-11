import { api, ApiError } from './api';
import { db, OutboxEntry } from './db';
import type { CreateSaleRequest, Sale } from '../features/sales/salesSlice';

// queueSale stores the request locally so the cashier can keep ringing
// up customers while offline. Each entry gets its own idempotency key
// (also serves as the local id) so the same request never double-creates
// when the network comes back.
export async function queueSale(req: CreateSaleRequest): Promise<OutboxEntry> {
  const id = req.idempotencyKey ?? (typeof crypto.randomUUID === 'function' ? crypto.randomUUID() : `${Date.now()}-${Math.random()}`);
  const entry: OutboxEntry = {
    id,
    request: { ...req, idempotencyKey: id },
    createdAt: Date.now(),
    attempts: 0,
  };
  await db.outbox.put(entry);
  return entry;
}

export async function outboxSize(): Promise<number> {
  return db.outbox.count();
}

// flushOutbox tries to POST every queued sale. Caller usually invokes
// this when window.online fires and on a periodic interval. Stops on the
// first network failure to preserve order (cash drawer reconciliation
// relies on order).
export async function flushOutbox(): Promise<Sale[]> {
  const entries = await db.outbox.orderBy('createdAt').toArray();
  const succeeded: Sale[] = [];
  for (const e of entries) {
    try {
      const { idempotencyKey, ...body } = e.request;
      const sale = await api<Sale>('/sales', { method: 'POST', body, idempotencyKey });
      await db.outbox.delete(e.id);
      succeeded.push(sale);
    } catch (err) {
      e.attempts += 1;
      e.lastError = err instanceof Error ? err.message : String(err);
      await db.outbox.put(e);
      // 4xx (bad request) won't fix itself on retry; surface to UI but
      // keep going so a malformed entry doesn't block legitimate ones.
      if (err instanceof ApiError && err.status >= 400 && err.status < 500) {
        continue;
      }
      // Network/5xx — likely will recover; stop the loop to preserve order.
      break;
    }
  }
  return succeeded;
}
