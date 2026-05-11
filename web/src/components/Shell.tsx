import { Link, useLocation } from 'react-router-dom';
import { LogOut, Receipt, LineChart, ShoppingCart, WifiOff, CloudUpload } from 'lucide-react';
import { PropsWithChildren } from 'react';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { logout, selectAuth } from '../features/auth/authSlice';
import { selectSession } from '../features/session/sessionSlice';
import { cn } from '../lib/cn';
import { useOutbox } from '../lib/useOutbox';

// Shell wraps every authenticated page with a header (brand + user +
// logout) and a left nav. Manager sees more items than cashier.
export function Shell({ children }: PropsWithChildren) {
  const auth = useAppSelector(selectAuth);
  const session = useAppSelector(selectSession);
  const dispatch = useAppDispatch();
  const { pathname } = useLocation();
  const { online, queued } = useOutbox();

  const navItems = [
    { to: '/cashier', label: 'Cashier', icon: ShoppingCart, roles: ['cashier', 'manager'] },
    { to: '/manager', label: 'Manager', icon: Receipt, roles: ['manager'] },
    { to: '/z-report', label: 'Z-Report', icon: LineChart, roles: ['manager'] },
  ].filter((n) => n.roles.includes(auth.user?.role ?? 'cashier'));

  return (
    <div className="min-h-screen flex flex-col">
      <header className="border-b border-surface-border bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-3">
          <div className="flex items-center gap-3">
            <div className="size-8 rounded-md bg-brand text-brand-fg grid place-items-center font-bold">K</div>
            <div>
              <h1 className="text-sm font-semibold">Kasir POS</h1>
              <p className="text-xs text-ink-muted">
                Terminal <span className="font-mono">{session.terminalId}</span>
                {session.current ? <span className="ml-2 badge">session open</span> : null}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-3">
            {!online && (
              <span className="flex items-center gap-1 rounded-full bg-amber-50 px-2 py-1 text-xs text-amber-700">
                <WifiOff className="size-3" /> Offline
              </span>
            )}
            {queued > 0 && (
              <span className="flex items-center gap-1 rounded-full bg-blue-50 px-2 py-1 text-xs text-blue-700">
                <CloudUpload className="size-3" /> {queued} pending sync
              </span>
            )}
            <div className="text-right">
              <div className="text-sm font-medium">{auth.user?.username}</div>
              <div className="text-xs text-ink-muted capitalize">{auth.user?.role}</div>
            </div>
            <button className="btn-ghost" onClick={() => dispatch(logout())} title="Logout">
              <LogOut className="size-4" />
            </button>
          </div>
        </div>
      </header>

      <div className="mx-auto flex w-full max-w-7xl flex-1 gap-4 px-4 py-4">
        <nav className="hidden w-44 shrink-0 md:block">
          <ul className="space-y-1">
            {navItems.map((n) => (
              <li key={n.to}>
                <Link
                  to={n.to}
                  className={cn(
                    'flex items-center gap-2 rounded-md px-3 py-2 text-sm hover:bg-white',
                    pathname.startsWith(n.to) ? 'bg-white font-medium' : 'text-ink-muted'
                  )}
                >
                  <n.icon className="size-4" />
                  {n.label}
                </Link>
              </li>
            ))}
          </ul>
        </nav>
        <main className="flex-1">{children}</main>
      </div>
    </div>
  );
}
