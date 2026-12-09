import type { Metadata } from "next";
import { Notice } from "@groomygaadi/ui";
import { VehiclesManager } from "@/components/vehicles-manager";
import { serverApi } from "@/lib/api";
import { cookieHeader } from "@/lib/session";

export const metadata: Metadata = {
  title: "Vehicles",
};

export default async function VehiclesPage() {
  const { data } = await serverApi(await cookieHeader()).GET("/v1/me/vehicles");

  if (!data) {
    return <Notice tone="critical">Your vehicles couldn&apos;t be loaded. Refresh the page to try again.</Notice>;
  }
  return <VehiclesManager vehicles={data.items ?? []} />;
}
