import type { Metadata } from "next";
import { Notice } from "@groomygaadi/ui";
import { AddressesManager } from "@/components/addresses-manager";
import { serverApi } from "@/lib/api";
import { cookieHeader } from "@/lib/session";

export const metadata: Metadata = {
  title: "Addresses",
};

export default async function AddressesPage() {
  const { data } = await serverApi(await cookieHeader()).GET("/v1/me/addresses");

  if (!data) {
    return <Notice tone="critical">Your addresses couldn&apos;t be loaded. Refresh the page to try again.</Notice>;
  }
  return <AddressesManager addresses={data.items ?? []} />;
}
