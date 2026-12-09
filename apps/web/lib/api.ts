import createClient from "openapi-fetch";
import type { paths } from "@groomygaadi/contracts/schema";

/** Typed client for the Go API (ADR-003). Paths and bodies come from the generated OpenAPI schema. */
export type ApiClient = ReturnType<typeof createClient<paths>>;

const apiOrigin = process.env.API_ORIGIN ?? "http://localhost:8080";

/**
 * Server components call the Go API directly. They forward the caller's cookies and never cache,
 * because every response here is either per-user or must reflect the latest catalogue.
 */
export function serverApi(cookie?: string): ApiClient {
  return createClient<paths>({
    baseUrl: apiOrigin,
    headers: cookie ? { cookie } : {},
    fetch: (request) => fetch(request, { cache: "no-store" }),
  });
}

/** Browser calls go through the same-origin /api proxy, so the session cookie is first-party. */
export const browserApi: ApiClient = createClient<paths>({ baseUrl: "/api" });
