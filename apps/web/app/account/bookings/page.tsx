import type { Metadata } from "next";
import Link from "next/link";
import { BookingsManager } from "@/components/bookings-manager";

export const metadata: Metadata = {
  title: "My bookings",
};

export default function AccountBookingsPage() {
  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="type-display-s">My bookings</h1>
          <p className="type-body-s text-fg-secondary">Upcoming and past doorstep service appointments.</p>
        </div>
        <Link
          href="/book"
          className="inline-flex h-control-m items-center rounded-xs border border-accent-edge bg-accent px-4 type-body-s font-semibold text-fg-on-accent hover:bg-accent-hover focus-visible:focus-ring"
        >
          New booking
        </Link>
      </header>
      <BookingsManager />
    </div>
  );
}
