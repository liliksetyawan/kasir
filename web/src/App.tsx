import { Navigate, Route, Routes } from 'react-router-dom';

import { LoginPage } from './pages/LoginPage';
import { CashierPage } from './pages/CashierPage';
import { ManagerPage } from './pages/ManagerPage';
import { ZReportPage } from './pages/ZReportPage';
import { useAppSelector } from './app/hooks';
import { selectAuth } from './features/auth/authSlice';
import { Shell } from './components/Shell';

// Top-level routes. Unauthenticated → /login. Authenticated → /cashier
// or /manager depending on role; either can land on /. The Shell wraps
// authenticated pages with the header + nav.
export function App() {
  const auth = useAppSelector(selectAuth);

  if (!auth.token) {
    return (
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="*" element={<Navigate to="/login" replace />} />
      </Routes>
    );
  }

  const home = auth.user?.role === 'manager' ? '/manager' : '/cashier';

  return (
    <Shell>
      <Routes>
        <Route path="/" element={<Navigate to={home} replace />} />
        <Route path="/cashier" element={<CashierPage />} />
        <Route path="/manager" element={<ManagerPage />} />
        <Route path="/z-report" element={<ZReportPage />} />
        <Route path="*" element={<Navigate to={home} replace />} />
      </Routes>
    </Shell>
  );
}
