"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Button, Notice, Skeleton, StatusChip } from "@groomygaadi/ui";
import { LiveTrackingCard } from "@/components/live-tracking-card";
import { formatPaise } from "@/lib/money";

type BookingItem = {
  id: string;
  ref: string;
  status: string;
  stage: string;
  fulfilment_mode: string;
  slot_start: string;
  slot_end: string;
  price_breakdown: { total_paise: number };
};

function formatSlotIST(startIso: string, endIso: string): string {
  const start = new Date(startIso);
  const end = new Date(endIso);
  const date = start.toLocaleDateString("en-IN", { day: "2-digit", month: "short", year: "numeric", timeZone: "Asia/Kolkata" });
  const t1 = start.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit", hour12: true, timeZone: "Asia/Kolkata" });
  const t2 = end.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit", hour12: true, timeZone: "Asia/Kolkata" });
  return `${date} · ${t1} – ${t2} IST`;
}

export function BookingsManager() {
  const [items, setItems] = useState<BookingItem[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  async function load() {
    try {
      const res = await fetch("/api/v1/me/bookings", { cache: "no-store" });
      if (!res.ok) throw new Error("Could not load your bookings.");
      const data = await res.json();
      setItems(data.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load bookings.");
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function handleCancel(id: string) {
    setBusyId(id);
    setError(null);
    try {
      const res = await fetch(`/api/v1/me/bookings/${id}/cancel`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": crypto.randomUUID(),
        },
        body: JSON.stringify({ reason: "Cancelled by customer" }),
      });
      if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        setError(data.detail ?? "Could not cancel booking.");
        return;
      }
      await load();
    } finally {
      setBusyId(null);
    }
  }

  if (items === null) {
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-28 w-full" />
        <Skeleton className="h-28 w-full" />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      {error ? <Notice tone="critical">{error}</Notice> : null}
      {items.length === 0 ? (
        <div className="flex flex-col items-start gap-4 rounded-s border border-line bg-surface p-6">
          <p className="type-body text-fg-secondary">You don&apos;t have any bookings yet.</p>
          <Link
            href="/book"
            className="inline-flex h-control-m items-center rounded-xs border border-accent-edge bg-accent px-4 type-body-s font-semibold text-fg-on-accent hover:bg-accent-hover focus-visible:focus-ring"
          >
            Book a service
          </Link>
        </div>
      ) : (
        <ul className="flex flex-col gap-4">
          {items.map((b) => (
            <li key={b.id} className="flex flex-col gap-3 rounded-s border border-line bg-surface p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="type-readout-m font-semibold">{b.ref}</span>
                <StatusChip tone={b.status === "CONFIRMED" ? "scheduled" : b.status === "CANCELLED" ? "critical" : "neutral"}>
                  {b.status}
                </StatusChip>
              </div>
              <p className="type-body-s text-fg-secondary">{formatSlotIST(b.slot_start, b.slot_end)}</p>
              {b.status === "CONFIRMED" ? <LiveTrackingCard bookingId={b.id} stage={b.stage} /> : null}
              <div className="flex flex-wrap items-center justify-between gap-4 border-t border-line pt-3">
                <span className="type-readout-s numeric font-semibold">
                  Estimated total: {formatPaise(b.price_breakdown.total_paise)}
                </span>
                {b.status === "CONFIRMED" && (b.stage === "PAYMENT_COMPLETED" || b.stage === "VEHICLE_DELIVERED") ? (
                  <Link href="/#reviews" className="type-body-s font-semibold text-fg-accent underline underline-offset-4">
                    Give a review
                  </Link>
                ) : b.status === "CONFIRMED" ? (
                  <Button variant="secondary" size="m" disabled={busyId === b.id} onClick={() => handleCancel(b.id)}>
                    {busyId === b.id ? "Cancelling…" : "Cancel booking"}
                  </Button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
