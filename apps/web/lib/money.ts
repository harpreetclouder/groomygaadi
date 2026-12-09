/**
 * Formats integer paise as Indian rupees (en-IN grouping, ₹ symbol). Money never passes through floats
 * before formatting (ADR-004). Drops ".00" for whole rupees; shows two decimals otherwise.
 */
export function formatPaise(paise: number): string {
  if (!Number.isInteger(paise)) {
    throw new RangeError(`money must be integer paise, got ${paise}`);
  }
  const whole = paise % 100 === 0;
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: "INR",
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: whole ? 0 : 2,
  }).format(paise / 100);
}
