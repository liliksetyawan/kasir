import { useEffect, useMemo, useState } from 'react';
import Decimal from 'decimal.js';
import { CreditCard, Plus, Trash2, Banknote, Smartphone, QrCode, ShoppingBasket } from 'lucide-react';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { fetchProducts, selectProducts, Product } from '../features/products/productsSlice';
import { addProduct, clear, remove, selectCart, selectSubtotal, setQty } from '../features/cart/cartSlice';
import { createSale, clearCurrent, selectSales } from '../features/sales/salesSlice';
import { openSession, selectSession } from '../features/session/sessionSlice';
import { formatIDR } from '../lib/money';
import { useLiveSales } from '../lib/useLiveSales';
import { Receipt } from '../components/Receipt';
import { queueSale } from '../lib/outbox';

// CashierPage is the main register screen: open-session prompt at the
// top (if no session), product grid on the left, cart + checkout on the
// right. Tax/discount come back from the server post-create — we display
// them on the receipt rather than predicting client-side.
export function CashierPage() {
  const dispatch = useAppDispatch();
  const products = useAppSelector(selectProducts);
  const cart = useAppSelector(selectCart);
  const subtotal = useAppSelector(selectSubtotal);
  const sales = useAppSelector(selectSales);
  const session = useAppSelector(selectSession);

  useLiveSales(`terminal:${session.terminalId}`);

  useEffect(() => {
    dispatch(fetchProducts());
  }, [dispatch]);

  const [openingFloat, setOpeningFloat] = useState('100000');
  const [method, setMethod] = useState<'cash' | 'card' | 'qris' | 'ewallet'>('cash');
  const [tendered, setTendered] = useState('');
  const [query, setQuery] = useState('');

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return products.items.filter((p) => !q || p.name.toLowerCase().includes(q) || p.sku.toLowerCase().includes(q));
  }, [products.items, query]);

  async function openTill() {
    await dispatch(openSession({ terminalId: session.terminalId, openingFloat }));
  }

  async function pay() {
    if (cart.lines.length === 0) return;
    const tenderedAmt = method === 'cash' ? tendered || subtotal : subtotal;
    const req = {
      terminal_id: session.terminalId,
      cash_session_id: session.current?.id,
      lines: cart.lines.map((l) => ({ product_id: l.productId, qty: l.qty })),
      payments: [{ method, amount: new Decimal(tenderedAmt).toFixed(2) }],
      idempotencyKey: typeof crypto.randomUUID === 'function' ? crypto.randomUUID() : `${Date.now()}-${Math.random()}`,
    };

    // Offline: queue to Dexie. The same idempotency key is reused on the
    // eventual flush so a partial-network case (request reached server,
    // response lost) doesn't double-create.
    if (!navigator.onLine) {
      await queueSale(req);
      dispatch(clear());
      setTendered('');
      return;
    }

    await dispatch(createSale(req));
    dispatch(clear());
    setTendered('');
  }

  if (!session.current) {
    return (
      <div className="card mx-auto max-w-md p-6">
        <h2 className="mb-1 text-lg font-semibold">Open cash drawer</h2>
        <p className="mb-4 text-sm text-ink-muted">
          Count the opening float, then start the shift. The drawer must be open before sales can be recorded.
        </p>
        <label className="label">Opening float (IDR)</label>
        <input className="input mb-4" value={openingFloat} onChange={(e) => setOpeningFloat(e.target.value)} />
        <button className="btn-primary w-full" onClick={openTill} disabled={session.loading}>
          {session.loading ? 'Opening…' : 'Open session'}
        </button>
        {session.error && <div className="mt-3 text-xs text-red-600">{session.error}</div>}
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-[2fr_1fr]">
      <section className="card p-4">
        <div className="mb-3 flex items-center gap-2">
          <ShoppingBasket className="size-4 text-ink-muted" />
          <h2 className="text-sm font-semibold">Catalog</h2>
          <input className="input ml-auto max-w-xs" placeholder="Search SKU or name" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
          {filtered.map((p) => (
            <ProductCard key={p.id} p={p} onAdd={() => dispatch(addProduct(p))} />
          ))}
          {filtered.length === 0 && (
            <div className="col-span-full py-12 text-center text-sm text-ink-muted">No matching products.</div>
          )}
        </div>
      </section>

      <aside className="space-y-4">
        <div className="card p-4">
          <h2 className="mb-2 text-sm font-semibold">Cart</h2>
          {cart.lines.length === 0 ? (
            <p className="py-6 text-center text-sm text-ink-muted">Tap a product to add it.</p>
          ) : (
            <ul className="divide-y divide-surface-border">
              {cart.lines.map((l) => (
                <li key={l.productId} className="flex items-center gap-2 py-2 text-sm">
                  <div className="flex-1">
                    <div className="font-medium">{l.name}</div>
                    <div className="text-xs text-ink-muted">{formatIDR(l.unitPrice)} ea.</div>
                  </div>
                  <input
                    type="number"
                    min={1}
                    className="input w-16 text-center"
                    value={l.qty}
                    onChange={(e) => dispatch(setQty({ productId: l.productId, qty: parseInt(e.target.value, 10) || 0 }))}
                  />
                  <div className="w-24 text-right font-mono text-sm">
                    {formatIDR(new Decimal(l.unitPrice).mul(l.qty))}
                  </div>
                  <button className="btn-ghost" onClick={() => dispatch(remove(l.productId))} aria-label="Remove">
                    <Trash2 className="size-4" />
                  </button>
                </li>
              ))}
            </ul>
          )}
          <div className="mt-3 flex justify-between border-t border-surface-border pt-3 text-sm">
            <span>Subtotal</span>
            <span className="font-mono font-semibold">{formatIDR(subtotal)}</span>
          </div>
        </div>

        <div className="card p-4">
          <h2 className="mb-2 text-sm font-semibold">Payment</h2>
          <div className="mb-3 grid grid-cols-4 gap-2">
            <MethodBtn active={method === 'cash'} onClick={() => setMethod('cash')} icon={Banknote} label="Cash" />
            <MethodBtn active={method === 'card'} onClick={() => setMethod('card')} icon={CreditCard} label="Card" />
            <MethodBtn active={method === 'qris'} onClick={() => setMethod('qris')} icon={QrCode} label="QRIS" />
            <MethodBtn active={method === 'ewallet'} onClick={() => setMethod('ewallet')} icon={Smartphone} label="E-Wallet" />
          </div>
          {method === 'cash' && (
            <>
              <label className="label">Tendered (IDR)</label>
              <input className="input mb-3" value={tendered} onChange={(e) => setTendered(e.target.value)} placeholder={subtotal} />
            </>
          )}
          <button className="btn-primary w-full" disabled={sales.submitting || cart.lines.length === 0} onClick={pay}>
            {sales.submitting ? 'Charging…' : `Charge ${formatIDR(subtotal)}`}
          </button>
          {sales.error && <div className="mt-2 text-xs text-red-600">{sales.error}</div>}
        </div>

        {sales.current && (
          <Receipt sale={sales.current} onClose={() => dispatch(clearCurrent())} />
        )}
      </aside>
    </div>
  );
}

function ProductCard({ p, onAdd }: { p: Product; onAdd: () => void }) {
  return (
    <button
      onClick={onAdd}
      className="card flex flex-col p-3 text-left hover:border-brand"
      disabled={p.stock <= 0}
    >
      <div className="mb-1 flex items-center justify-between">
        <span className="text-xs font-mono text-ink-muted">{p.sku}</span>
        <span className="badge">stk {p.stock}</span>
      </div>
      <div className="mb-2 text-sm font-medium">{p.name}</div>
      <div className="mt-auto flex items-center justify-between">
        <span className="font-mono text-sm">{formatIDR(p.unit_price)}</span>
        <Plus className="size-4 text-brand" />
      </div>
    </button>
  );
}

function MethodBtn({
  active,
  onClick,
  icon: Icon,
  label,
}: {
  active: boolean;
  onClick: () => void;
  icon: typeof CreditCard;
  label: string;
}) {
  return (
    <button
      onClick={onClick}
      className={`btn ${active ? 'bg-ink text-white' : 'btn-outline'} flex-col py-2`}
    >
      <Icon className="size-4" />
      <span className="text-[10px]">{label}</span>
    </button>
  );
}
