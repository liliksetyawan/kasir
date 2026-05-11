import { useEffect } from 'react';

import { useAppDispatch, useAppSelector } from '../app/hooks';
import { livePush, Sale } from '../features/sales/salesSlice';
import { selectAuth } from '../features/auth/authSlice';
import { selectSession } from '../features/session/sessionSlice';

// useLiveSales subscribes to the /ws endpoint for the configured topic
// and dispatches each sale.completed event into the Redux store. Manager
// dashboards subscribe to "manager"; cashier UIs subscribe to their own
// terminal topic so other terminals' sales don't pollute the feed.
export function useLiveSales(topic: string) {
  const dispatch = useAppDispatch();
  const auth = useAppSelector(selectAuth);
  const session = useAppSelector(selectSession);

  useEffect(() => {
    if (!auth.token) return;
    const wsURL = new URL('/ws', window.location.origin);
    wsURL.protocol = wsURL.protocol === 'https:' ? 'wss:' : 'ws:';
    wsURL.searchParams.set('token', auth.token);
    wsURL.searchParams.set('topic', topic);

    let ws: WebSocket | null = new WebSocket(wsURL.toString());
    let retry: number | null = null;

    function connect() {
      ws = new WebSocket(wsURL.toString());
      ws.onmessage = (e) => {
        try {
          const env = JSON.parse(e.data) as { type: string; data: unknown };
          if (env.type === 'sale.completed') {
            dispatch(livePush(env.data as Sale));
          }
        } catch {
          /* ignore */
        }
      };
      ws.onclose = () => {
        // Exponential-flavor backoff would be nicer; this is fine for
        // a demo — reconnects after ~2s of network blip.
        retry = window.setTimeout(connect, 2000);
      };
    }

    ws.onmessage = (e) => {
      try {
        const env = JSON.parse(e.data) as { type: string; data: unknown };
        if (env.type === 'sale.completed') {
          dispatch(livePush(env.data as Sale));
        }
      } catch {
        /* ignore */
      }
    };
    ws.onclose = () => {
      retry = window.setTimeout(connect, 2000);
    };

    return () => {
      if (retry) window.clearTimeout(retry);
      if (ws) {
        ws.onclose = null;
        ws.close();
      }
    };
    // Subscribed once per (token, topic, terminalId) tuple — terminalId is
    // already baked into topic for cashier UIs.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [auth.token, topic, session.terminalId]);
}
