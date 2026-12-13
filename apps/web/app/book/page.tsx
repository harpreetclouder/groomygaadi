import type { Metadata } from "next";
import { Notice } from "@groomygaadi/ui";
import { BookingFlow } from "@/components/booking-flow";
import { isUuid, loadServices } from "@/lib/catalogue";
import { requireCustomer } from "@/lib/session";

export const metadata: Metadata = {
  title: "Book a service",
};

type SearchParams = Promise<{ service?: string }>;

export default async function BookPage({ searchParams }: { searchParams: SearchParams }) {
  const { service } = await searchParams;
  const initialServiceId = isUuid(service) ? service : undefined;
  await requireCustomer(initialServiceId ? `/book?service=${initialServiceId}` : "/book");

  const services = await loadServices();
  if (!services) {
    return (
      <div className="pt-10">
        <Notice tone="critical">We couldn&apos;t load services right now. Refresh to try again.</Notice>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6 pt-8">
      <header className="flex flex-col gap-2">
        <p className="type-label text-fg-accent">Doorstep booking · South Bangalore</p>
        <h1 className="type-display-m">Book a service</h1>
        <p className="type-body text-fg-secondary">
          Pick a date from 5 January 2027 and a 90-minute arrival window between 10:00 AM and 9:00 PM IST. No extra work starts without your approval.
        </p>
      </header>
      <BookingFlow services={services} initialServiceId={initialServiceId} />
    </div>
  );
}
