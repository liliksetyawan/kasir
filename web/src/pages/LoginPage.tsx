import { FormEvent, useState } from 'react';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { login, selectAuth } from '../features/auth/authSlice';

// LoginPage. Demo creds are surfaced as placeholders to keep the README
// "make run + click in" flow friction-free.
export function LoginPage() {
  const dispatch = useAppDispatch();
  const auth = useAppSelector(selectAuth);
  const [username, setUsername] = useState('cashier');
  const [password, setPassword] = useState('cashier123');

  async function submit(e: FormEvent) {
    e.preventDefault();
    await dispatch(login({ username, password }));
  }

  return (
    <div className="min-h-screen grid place-items-center bg-surface-muted px-4">
      <form onSubmit={submit} className="card w-full max-w-sm p-6">
        <div className="mb-6 flex items-center gap-3">
          <div className="size-10 rounded-md bg-brand text-brand-fg grid place-items-center font-bold">K</div>
          <div>
            <h1 className="text-lg font-semibold">Kasir POS</h1>
            <p className="text-xs text-ink-muted">Sign in to your terminal</p>
          </div>
        </div>

        <label className="label" htmlFor="u">Username</label>
        <input id="u" className="input mb-3" value={username} onChange={(e) => setUsername(e.target.value)} autoFocus />

        <label className="label" htmlFor="p">Password</label>
        <input id="p" type="password" className="input mb-4" value={password} onChange={(e) => setPassword(e.target.value)} />

        {auth.error && <div className="mb-3 text-xs text-red-600">{auth.error}</div>}

        <button type="submit" className="btn-primary w-full" disabled={auth.loading}>
          {auth.loading ? 'Signing in…' : 'Sign in'}
        </button>

        <div className="mt-4 text-center text-xs text-ink-muted">
          Demo: <span className="font-mono">manager/manager123</span> · <span className="font-mono">cashier/cashier123</span>
        </div>
      </form>
    </div>
  );
}
