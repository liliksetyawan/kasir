import { Printer, X } from 'lucide-react';

import { Sale } from '../features/sales/salesSlice';
import { formatIDR } from '../lib/money';

// Receipt is the post-sale summary. Kept narrow + monospaced like a real
// printer roll. window.print() prints just the receipt thanks to the
// print-media CSS in styles.css (added in a later phase if needed).
export function Receipt({ sale, onClose }: { sale: Sale; onClose: () => void }) {
  return (
    <div className="card p-4">
      <div className="mb-2 flex items-center justify-between">
        <h2 className="text-sm font-semibold">Receipt</h2>
        <div className="flex items-center gap-1">
          <button className="btn-ghost" onClick={() => window.print()} aria-label="Print">
            <Printer className="size-4" />
          </button>
          <button className="btn-ghost" onClick={onClose} aria-label="Close">
            <X className="size-4" />
          </button>
        </div>
      </div>
      <div className="rounded-md bg-surface-muted p-3 font-mono text-xs">
        <div className="mb-2 text-center">
          <div className="font-semibold">KASIR POS</div>
          <div className="text-ink-muted">Terminal {sale.terminal_id}</div>
          <div className="text-ink-muted">{new Date(sale.created_at).toLocaleString()}</div>
        </div>
        <div className="border-y border-dashed border-ink-muted py-2">
          {sale.lines.map((l) => (
            <div key={l.id} className="flex">
              <span className="flex-1">{l.name} ×{l.qty}</span>
              <span>{formatIDR(l.line_total)}</span>
            </div>
          ))}
        </div>
        <Row label="Subtotal" value={sale.subtotal} />
        <Row label="Discount" value={`- ${formatIDR(sale.discount)}`} raw />
        <Row label="Tax" value={sale.tax} />
        <Row label="Total" value={sale.total} bold />
        <Row label="Paid" value={sale.paid} />
        <Row label="Change" value={sale.change} />
        <div className="mt-2 text-center text-ink-muted">Terima kasih · Thank you</div>
      </div>
    </div>
  );
}

function Row({ label, value, bold, raw }: { label: string; value: string; bold?: boolean; raw?: boolean }) {
  return (
    <div className={`flex ${bold ? 'font-semibold' : ''}`}>
      <span className="flex-1">{label}</span>
      <span>{raw ? value : formatIDR(value)}</span>
    </div>
  );
}
