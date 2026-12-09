import type { components } from "@groomygaadi/contracts/schema";
import { serverApi } from "./api";
import { formatPaise } from "./money";

export type ServiceCategory = components["schemas"]["ServiceCategory"];
export type ServiceSummary = components["schemas"]["ServiceSummary"];

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Query values are untrusted: only well-formed UUIDs are forwarded to the API. */
export function isUuid(value: string | undefined): value is string {
  return value !== undefined && UUID.test(value);
}

/*
 * Loaders return null when the API is unreachable or refuses the call. Pages show a retryable notice for null,
 * so an outage never looks like an empty catalogue.
 */

export async function loadCategories(): Promise<ServiceCategory[] | null> {
  try {
    const { data } = await serverApi().GET("/v1/public/categories");
    return data?.items ?? null;
  } catch {
    return null;
  }
}

export async function loadServices(categoryId?: string): Promise<ServiceSummary[] | null> {
  try {
    const { data } = await serverApi().GET("/v1/public/services", {
      params: { query: { category_id: categoryId } },
    });
    return data?.items ?? null;
  } catch {
    return null;
  }
}

/** With a model id, the API returns the price computed for that vehicle segment. */
export async function loadService(serviceId: string, modelId?: string): Promise<ServiceSummary | null> {
  try {
    const { data } = await serverApi().GET("/v1/public/services/{service_id}", {
      params: { path: { service_id: serviceId }, query: { vehicle_model_id: modelId } },
    });
    return data ?? null;
  } catch {
    return null;
  }
}

/** Builds catalogue links that keep the chosen car and category, so filters survive navigation. */
export function servicesHref(params: { category?: string; make?: string; model?: string }): string {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value) query.set(key, value);
  }
  const qs = query.toString();
  return qs ? `/services?${qs}` : "/services";
}

export function startingPriceLabel(paise: number | null | undefined): string {
  return paise == null ? "Price not published yet" : `From ${formatPaise(paise)}`;
}
