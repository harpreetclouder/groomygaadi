/** Joins class names, skipping falsy parts. Tailwind classes stay literal so the scanner can find them. */
export function cn(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(" ");
}
