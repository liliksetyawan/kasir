import { useMemo, useState } from 'react';
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer } from 'recharts';
import Decimal from 'decimal.js';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { closeSession, selectSession } from '../features/session/sessionSlice';
import { selectSales } from '../features/sales/salesSlice';
import { formatIDR } from '../lib/money';

// ZReportPage is end-of-shift: count cash + close, then see what the
// drawer expected vs. what was counted. Bar chart breaks sales out by
// hour so the manager can eyeball traffic patterns.
export function ZReportPage() {
  const session = useAppSelector(selectSession);
  const sales = useAppSelector(selectSales);
  const dispatch = useAppDispatch();
  const [counted, setCounted] = useState('0');

  const hourly = useMemo(() => {
    const buckets = new Map<string, Decimal>();
    for (const s of sales.recent) {
      const d = new Date(s.created_at);
      const key = `${d.getHours()}:00`;
      buckets.set(key, (buckets.get(key) ?? new Decimal(0)).add(new Decimal(s.total)));
    }
    return Array.from(buckets.entries())
      .sort((a, b) => parseInt(a[0]) - parseInt(b[0]))
      .map(([hour, total]) => ({ hour, total: total.toNumber() }));
  }, [sales.recent]);

  async function close() {
    if (!session.current) return;
    await dispatch(closeSession({ id: session.current.id, countedCash: counted }));
  }

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold">Z-Report</h2>

      <section className="card p-4">
        <h3 className="mb-2 text-sm font-semibold">Sales by hour</h3>
        <div className="h-64">
          <ResponsiveContainer>
            <BarChart data={hourly}>
              <XAxis dataKey="hour" />
              <YAxis tickFormatter={(v) => formatIDR(v)} width={100} />
              <Tooltip formatter={(v: number) => formatIDR(v)} />
              <Bar dataKey="total" fill="hsl(160 84% 39%)" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </section>

      {session.current ? (
        <section className="card p-4">
          <h3 className="mb-2 text-sm font-semibold">Close drawer</h3>
          <p className="mb-3 text-sm text-ink-muted">
            Count the cash in the drawer and enter the total. Variance = counted − expected.
          </p>
          <label className="label">Counted cash (IDR)</label>
          <input className="input mb-3" value={counted} onChange={(e) => setCounted(e.target.value)} />
          <button className="btn-primary" onClick={close}>Close session</button>
        </section>
      ) : null}

      {session.zReport && (
        <section className="card p-4">
          <h3 className="mb-2 text-sm font-semibold">Last Z-Report</h3>
          <dl className="grid grid-cols-2 gap-2 text-sm">
            <ZRow label="Opening float" value={formatIDR(session.zReport.session.opening_float)} />
            <ZRow label="Cash in" value={formatIDR(session.zReport.cash_in)} />
            <ZRow label="Cash out (refunds)" value={formatIDR(session.zReport.cash_out)} />
            <ZRow label="Expected" value={formatIDR(session.zReport.expected_cash)} />
            <ZRow label="Counted" value={formatIDR(session.zReport.counted_cash)} />
            <ZRow
              label="Variance"
              value={formatIDR(session.zReport.variance)}
              highlight={!new Decimal(session.zReport.variance).eq(0)}
            />
          </dl>
        </section>
      )}
    </div>
  );
}

function ZRow({ label, value, highlight }: { label: string; value: string; highlight?: boolean }) {
  return (
    <>
      <dt className="text-ink-muted">{label}</dt>
      <dd className={`text-right font-mono ${highlight ? 'text-red-600 font-semibold' : ''}`}>{value}</dd>
    </>
  );
}
