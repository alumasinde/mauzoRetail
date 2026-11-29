// Display-only money formatting. Arithmetic on money happens in Go (pkg/money);
// the UI never parses amounts into floats to calculate.

const AMOUNT_RE = /^(-)?(\d+)(?:\.(\d+))?$/;

/**
 * Formats a decimal string ("1234567.5") as "KSh 1,234,567.50".
 * Rounds half-up to 2 decimals using string arithmetic (no float conversion).
 */
export function formatMoney(amount: string, symbol = 'KSh'): string {
  const m = AMOUNT_RE.exec(amount.trim());
  if (!m) return amount;
  const [, neg, intRaw = '0', fracRaw = ''] = m;

  let cents = BigInt(intRaw + (fracRaw + '00').slice(0, 2));
  if ((fracRaw[2] ?? '0') >= '5') cents += 1n;

  const int = (cents / 100n).toString();
  const frac = (cents % 100n).toString().padStart(2, '0');
  const grouped = int.replace(/\B(?=(\d{3})+(?!\d))/g, ',');
  const sign = neg && cents !== 0n ? '-' : '';
  return `${sign}${symbol ? symbol + ' ' : ''}${grouped}.${frac}`;
}

// ─── Decimal-string arithmetic ────────────────────────────────────────────────
//
// The till needs a live cart total before checkout, and "the UI never parses
// amounts into floats". These helpers do exact integer math at a fixed
// 6-decimal scale — enough for qty(3dp) × price(2dp) — then re-serialise.
// Server totals stay authoritative; these are for display + validation only.

const SCALE = 1_000_000n; // 6 decimal places

function toUnits(raw: string): bigint {
  const m = AMOUNT_RE.exec(raw.trim());
  if (!m) return 0n;
  const [, neg, intRaw = '0', fracRaw = ''] = m;
  const frac = (fracRaw + '000000').slice(0, 6);
  const v = BigInt(intRaw) * SCALE + BigInt(frac);
  return neg ? -v : v;
}

function fromUnits(v: bigint): string {
  const neg = v < 0n;
  const a = neg ? -v : v;
  const int = (a / SCALE).toString();
  const frac = (a % SCALE).toString().padStart(6, '0').replace(/0+$/, '');
  return (neg && a !== 0n ? '-' : '') + int + (frac ? '.' + frac : '');
}

/** Exact decimal-string add. */
export function addMoney(a: string, b: string): string {
  return fromUnits(toUnits(a) + toUnits(b));
}

/** Exact decimal-string subtract (a − b); may be negative. */
export function subMoney(a: string, b: string): string {
  return fromUnits(toUnits(a) - toUnits(b));
}

/** Exact decimal-string multiply (qty × price). */
export function mulMoney(a: string, b: string): string {
  return fromUnits((toUnits(a) * toUnits(b)) / SCALE);
}

/** Compare two decimal strings: −1, 0 or 1. */
export function cmpMoney(a: string, b: string): number {
  const d = toUnits(a) - toUnits(b);
  return d < 0n ? -1 : d > 0n ? 1 : 0;
}
