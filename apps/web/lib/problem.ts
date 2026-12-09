/** RFC 9457 problem body as served by the Go API (services/api/internal/platform/problem). */
export interface Problem {
  status?: number;
  code?: string;
  title?: string;
  detail?: string;
  retry_after_seconds?: number | null;
  errors?: Array<{ field: string; message: string }>;
}

export function asProblem(value: unknown): Problem {
  return value !== null && typeof value === "object" ? (value as Problem) : {};
}

/** Human wait time for retry messages. Never shows raw seconds above one minute. */
export function formatWait(seconds: number | null | undefined): string {
  if (!seconds || seconds <= 0) return "a moment";
  if (seconds < 60) return `${seconds} seconds`;
  const minutes = Math.ceil(seconds / 60);
  return minutes === 1 ? "1 minute" : `${minutes} minutes`;
}

/**
 * Maps a stable error code to copy that says what happened and what to do next (DESIGN_SYSTEM §1.2).
 * Clients branch on `code`, never on `title` or `detail`, except for codes whose detail is written for the user.
 */
export function describeProblem(problem: Problem, fallback = "Something went wrong on our side. Try again in a moment."): string {
  switch (problem.code) {
    case "RATE_LIMITED":
      return `Too many attempts. Try again in ${formatWait(problem.retry_after_seconds)}.`;
    case "OTP_LOCKED":
      return `Too many wrong codes. Request a new code in ${formatWait(problem.retry_after_seconds)}.`;
    case "OTP_INVALID":
      return "That code didn't work. Check the digits and try again.";
    case "OTP_EXPIRED":
      return "That code has expired. Request a new one.";
    case "UNAUTHENTICATED":
      return "Your session has ended. Sign in again.";
    case "VERSION_CONFLICT":
      return "This was changed elsewhere. Reload the page and try again.";
    case "VALIDATION_FAILED":
    case "ALREADY_EXISTS":
    case "NOT_FOUND":
      return problem.detail ?? fallback;
    default:
      return fallback;
  }
}
