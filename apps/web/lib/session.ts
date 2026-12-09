import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { serverApi } from "./api";

/** Forwards the caller's cookies to the Go API for server-side reads. */
export async function cookieHeader(): Promise<string> {
  return (await cookies()).toString();
}

/**
 * Guard for customer pages. A 401 sends the visitor to sign-in with a return path; any other failure
 * throws, so the error boundary shows a retryable message instead of a misleading redirect.
 */
export async function requireCustomer(returnPath: string) {
  const api = serverApi(await cookieHeader());
  const { data, response } = await api.GET("/v1/me/profile");
  if (response.status === 401) {
    redirect(`/login?next=${encodeURIComponent(returnPath)}`);
  }
  if (!data) {
    throw new Error(`profile lookup failed with status ${response.status}`);
  }
  return data;
}
