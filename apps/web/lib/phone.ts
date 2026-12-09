/**
 * Client-side hint for Indian mobile numbers: 10 digits starting 6 to 9, optionally prefixed by +91.
 * The API validates authoritatively; this only saves a round trip and gives plain-language errors.
 */
export function normalisePhone(input: string): string | null {
  let digits = input.replace(/[\s\-()]/g, "");
  if (digits.startsWith("+91")) digits = digits.slice(3);
  return /^[6-9]\d{9}$/.test(digits) ? `+91${digits}` : null;
}

/** Shows a stored E.164 number as "+91 98450 12345" for display. */
export function displayPhone(e164: string): string {
  const national = e164.replace(/^\+91/, "");
  return national.length === 10 ? `+91 ${national.slice(0, 5)} ${national.slice(5)}` : e164;
}

/** Only same-site relative paths are allowed after sign-in (no open redirects). */
export function safeNextPath(next: string | undefined | null, fallback = "/account"): string {
  if (!next || !next.startsWith("/") || next.startsWith("//") || next.includes("\\")) return fallback;
  return next;
}
