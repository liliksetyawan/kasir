import Decimal from 'decimal.js';

// Money is the Decimal alias used throughout the SPA. Imported from the
// dedicated module so swapping to a different big-decimal library later
// is one find-and-replace.
export const Money = Decimal;
export type MoneyT = Decimal;

const IDR = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0, // IDR uses whole rupiah
});

export function formatIDR(v: MoneyT | string | number): string {
  return IDR.format(new Decimal(v).toNumber());
}

export function parseMoney(s: string): MoneyT {
  return new Decimal(s || '0');
}
