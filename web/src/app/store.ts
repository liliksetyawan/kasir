import { configureStore } from '@reduxjs/toolkit';

import authReducer, { hydrate } from '../features/auth/authSlice';
import productsReducer from '../features/products/productsSlice';
import cartReducer from '../features/cart/cartSlice';
import salesReducer from '../features/sales/salesSlice';
import sessionReducer from '../features/session/sessionSlice';

export const store = configureStore({
  reducer: {
    auth: authReducer,
    products: productsReducer,
    cart: cartReducer,
    sales: salesReducer,
    session: sessionReducer,
  },
});

// Restore the JWT from localStorage on cold boot so reloads don't kick
// the cashier back to the login screen mid-shift.
store.dispatch(hydrate());

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
