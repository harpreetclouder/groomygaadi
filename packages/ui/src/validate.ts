/**
 * Client checks that match the API. They save a round trip and use the same plain-language
 * messages. The server remains the authority (DESIGN_SYSTEM §6.3: blur and submit, not each keystroke).
 */

const EMAIL = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;
const PINCODE = /^[1-9][0-9]{5}$/;
const COUPON = /^GG200-[ABCDEFGHJKLMNPQRSTUVWXYZ23456789]{6}$/;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export type Check = (value: string) => string | undefined;

function lengthOf(value: string): number {
  return [...value].length;
}

/** Drops empty messages so a submit handler can test Object.keys(errors).length. */
export function fieldErrors<T extends string>(
  entries: Partial<Record<T, string | undefined>>,
): Partial<Record<T, string>> {
  const out: Partial<Record<T, string>> = {};
  for (const key of Object.keys(entries) as T[]) {
    const message = entries[key];
    if (message) out[key] = message;
  }
  return out;
}

export function checkEmail(value: string, required = true): string | undefined {
  const v = value.trim();
  if (!v) return required ? "Enter a valid email address." : undefined;
  if (v.length > 254 || !EMAIL.test(v)) return "Enter a valid email address.";
  return undefined;
}

/** 10 digits starting 6–9, with optional +91 and spacing. Returns E.164 or null. */
export function indianMobileE164(input: string): string | null {
  let digits = input.replace(/[\s\-()]/g, "");
  if (digits.startsWith("+91")) digits = digits.slice(3);
  return /^[6-9]\d{9}$/.test(digits) ? `+91${digits}` : null;
}

export function checkIndianMobile(value: string): string | undefined {
  return indianMobileE164(value) ? undefined : "Enter a valid 10-digit mobile number.";
}

export function checkPincode(value: string, required = true): string | undefined {
  const v = value.trim();
  if (!v) return required ? "Enter a valid 6-digit pincode." : undefined;
  return PINCODE.test(v) ? undefined : "Enter a valid 6-digit pincode.";
}

export function checkName(value: string, required = true): string | undefined {
  return checkBounded(value, {
    required,
    max: 120,
    empty: "Enter your name.",
    tooLong: "Use 1 to 120 characters.",
  });
}

export function checkBounded(
  value: string,
  opts: { required?: boolean; max: number; min?: number; empty: string; tooLong: string },
): string | undefined {
  const v = value.trim();
  if (!v) return opts.required === false ? undefined : opts.empty;
  const n = lengthOf(v);
  if (n < (opts.min ?? 1)) return opts.empty;
  if (n > opts.max) return opts.tooLong;
  return undefined;
}

export function checkOptionalMax(value: string, max: number, tooLong: string): string | undefined {
  return lengthOf(value.trim()) > max ? tooLong : undefined;
}

export function checkRegistration(value: string): string | undefined {
  const raw = value.trim();
  const norm = raw.toUpperCase().replace(/[^A-Z0-9]/g, "");
  if (norm.length < 4 || norm.length > 12 || raw.length > 20) {
    return "Enter 4 to 12 letters and digits.";
  }
  return undefined;
}

export function checkYear(value: string): string | undefined {
  const v = value.trim();
  if (!v) return undefined;
  if (!/^\d{4}$/.test(v)) return "Enter a year between 1980 and 2100.";
  const year = Number(v);
  if (year < 1980 || year > 2100) return "Enter a year between 1980 and 2100.";
  return undefined;
}

export function checkOdometer(value: string): string | undefined {
  const v = value.trim();
  if (!v) return undefined;
  if (!/^\d+$/.test(v)) return "Enter a value between 0 and 2,000,000 km.";
  const km = Number(v);
  if (km > 2_000_000) return "Enter a value between 0 and 2,000,000 km.";
  return undefined;
}

/** Launch coupons are GG200- plus 6 characters from the unambiguous alphabet. Empty is allowed. */
export function checkCoupon(value: string): string | undefined {
  const v = value.trim().toUpperCase();
  if (!v) return undefined;
  return COUPON.test(v) ? undefined : "Enter a launch code like GG200-ABC234.";
}

/** Sign-in codes are 5 digits while SMS is static, and 6 once a provider sends them. */
export function checkOtp(value: string): string | undefined {
  return /^[0-9]{5,6}$/.test(value.trim()) ? undefined : "Enter the sign-in code.";
}

export function checkUuid(value: string, message = "Enter a valid id."): string | undefined {
  const v = value.trim();
  if (!v) return message;
  return UUID.test(v) ? undefined : message;
}

export function focusFirstInvalid(form: HTMLFormElement) {
  requestAnimationFrame(() => {
    form.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
  });
}
