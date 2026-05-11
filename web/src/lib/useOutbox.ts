import { useEffect, useState } from 'react';

import { flushOutbox, outboxSize } from './outbox';
import { useAppDispatch } from '../app/hooks';
import { livePush } from '../features/sales/salesSlice';

// useOutbox keeps a counter of queued sales and auto-flushes when the
// browser reports online. Returns { online, queued } so the Shell can
// surface a status badge to the cashier.
export function useOutbox() {
  const dispatch = useAppDispatch();
  const [online, setOnline] = useState<boolean>(navigator.onLine);
  const [queued, setQueued] = useState<number>(0);

  useEffect(() => {
    let stopped = false;

    async function refresh() {
      if (stopped) return;
      setQueued(await outboxSize());
    }

    async function flush() {
      const succeeded = await flushOutbox();
      for (const s of succeeded) dispatch(livePush(s));
      refresh();
    }

    function on() { setOnline(true); flush(); }
    function off() { setOnline(false); }

    window.addEventListener('online', on);
    window.addEventListener('offline', off);
    const t = window.setInterval(refresh, 5000);

    refresh();
    if (navigator.onLine) flush();

    return () => {
      stopped = true;
      window.removeEventListener('online', on);
      window.removeEventListener('offline', off);
      window.clearInterval(t);
    };
  }, [dispatch]);

  return { online, queued };
}
