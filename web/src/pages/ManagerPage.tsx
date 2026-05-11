import { useEffect, useMemo } from 'react';
import Decimal from 'decimal.js';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { fetchSales, refundSale, selectSales } from '../features/sales/salesSlice';
import { fetchProducts, selectProducts } from '../features/products/productsSlice';
import { useLiveSales } from '../lib/useLiveSales';
import { formatIDR } from '../lib/money';

// ManagerPage shows: today's sales counters, the live sales feed, and a
// product table with stock at-a-glance. Refund button on each row.
export function ManagerPage() {
  const dispatch = useAppDispatch();
  const sales = useAppSelector(selectSales);
  const products = useAppSelector(selectProducts);

  useLiveSales('manager');

  useEffect(() => {
    dispatch(fetchSales(null));
    dispatch(fetchProducts());
  }, [dispatch]);

  const today = useMemo(() => {
    const t0 = new Date();
    t0.setHours(0, 0, 0, 0);
    const todays = sales.recent.filter((s) => new Date(s.created_at) >= t0);
    const gross = todays.reduce((sum, s) => sum.add(new Decimal(s.total)), new Decimal(0));
    const refunds = todays.filter((s) => s.original_sale_id).length;
    return { count: todays.length, gross: gross.toFixed(2), refunds };
  }, [sales.recent]);

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <Stat label="Sales today" value={today.count.toString()} />
        <Stat label="Gross today" value={formatIDR(today.gross)} />
        <Stat label="Refunds today" value={today.refunds.toString()} />
      </div>

      <section className="card p-4">
        <h2 className="mb-2 text-sm font-semibold">Live sales feed</h2>
        <div className="max-h-96 overflow-auto">
          <table className="w-full text-sm">
            <thead className="text-left text-xs text-ink-muted">
              <tr>
                <th className="py-1">When</th>
                <th>Terminal</th>
                <th>Status</th>
                <th className="text-right">Total</th>
                <th></th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-border">
              {sales.recent.map((s) => (
                <tr key={s.id}>
                  <td className="py-2 text-xs font-mono">{new Date(s.created_at).toLocaleTimeString()}</td>
                  <td className="text-xs">{s.terminal_id}</td>
                  <td>
                    <span className="badge">{s.status}</span>
                    {s.original_sale_id && <span className="ml-1 badge">refund</span>}
                  </td>
                  <td className="text-right font-mono">{formatIDR(s.total)}</td>
                  <td className="text-right">
                    {s.status === 'COMPLETED' && !s.original_sale_id && (
                      <button className="btn-ghost text-xs" onClick={() => dispatch(refundSale(s.id))}>
                        Refund
                      </button>
                    )}
                  </td>
                </tr>
              ))}
              {sales.recent.length === 0 && (
                <tr>
                  <td colSpan={5} className="py-6 text-center text-ink-muted">No sales yet.</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>

      <section className="card p-4">
        <h2 className="mb-2 text-sm font-semibold">Products ({products.items.length})</h2>
        <table className="w-full text-sm">
          <thead className="text-left text-xs text-ink-muted">
            <tr>
              <th className="py-1">SKU</th>
              <th>Name</th>
              <th className="text-right">Price</th>
              <th className="text-right">Stock</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-surface-border">
            {products.items.map((p) => (
              <tr key={p.id}>
                <td className="py-2 font-mono text-xs">{p.sku}</td>
                <td>{p.name}</td>
                <td className="text-right font-mono">{formatIDR(p.unit_price)}</td>
                <td className="text-right">{p.stock}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="card p-4">
      <div className="text-xs text-ink-muted">{label}</div>
      <div className="mt-1 font-mono text-lg font-semibold">{value}</div>
    </div>
  );
}
