"use client";

import { useCallback, useEffect, useState } from "react";

interface TrackingView {
  booking_id: string;
  booking_ref: string;
  stage: string;
  tracking_active: boolean;
  mechanic_name?: string;
  destination: { lat: number; lng: number };
  mechanic_location: {
    lat: number;
    lng: number;
    accuracy_m?: number;
    updated_at: string;
  } | null;
  distance_m?: number;
  eta_minutes?: number;
}

function formatDistance(meters?: number) {
  if (meters === undefined) return "—";
  if (meters < 1000) return `${meters} m`;
  return `${(meters / 1000).toFixed(1)} km`;
}

export function LiveTrackingCard({ bookingId, stage }: { bookingId: string; stage: string }) {
  const [data, setData] = useState<TrackingView | null>(null);

  const poll = useCallback(async () => {
    try {
      const res = await fetch(`/api/v1/me/bookings/${bookingId}/tracking`, { cache: "no-store" });
      if (res.ok) {
        setData((await res.json()) as TrackingView);
      }
    } catch {
      // keep previous snapshot on transient network hiccup
    }
  }, [bookingId]);

  useEffect(() => {
    void poll();
    const timer = setInterval(() => void poll(), 5000);
    return () => clearInterval(timer);
  }, [poll]);

  const loc = data?.mechanic_location;
  const activeStage = data?.stage ?? stage;

  if (!data?.tracking_active && activeStage === "BOOKING_CONFIRMED") {
    return (
      <div className="rounded-xs border border-line bg-surface-sunken px-3.5 py-2.5 type-body-s text-fg-secondary">
        Live mechanic tracking will activate automatically once your mechanic checks in.
      </div>
    );
  }

  const bbox = loc
    ? `${(loc.lng - 0.008).toFixed(5)},${(loc.lat - 0.006).toFixed(5)},${(loc.lng + 0.008).toFixed(5)},${(loc.lat + 0.006).toFixed(5)}`
    : null;

  return (
    <div className="flex flex-col gap-3 rounded-xs border border-line bg-surface-sunken p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <p className="type-label text-fg-accent">
            {data?.tracking_active ? "Live Mechanic Tracking · Active" : "Mechanic Assigned"}
          </p>
          <p className="mt-0.5 type-body-s font-medium text-fg">
            {data?.mechanic_name ? `Mechanic: ${data.mechanic_name}` : "Assigned mechanic"} ·{" "}
            <span className="font-mono text-xs text-fg-secondary">{activeStage.replaceAll("_", " ")}</span>
          </p>
        </div>
        {data?.tracking_active && loc && (
          <div className="flex items-center gap-3 font-mono text-xs">
            <span className="rounded-xs border border-line bg-surface px-2.5 py-1 text-fg">
              {formatDistance(data.distance_m)} away
            </span>
            <span className="rounded-xs border border-accent-edge bg-accent px-2.5 py-1 font-semibold text-fg-on-accent">
              ETA ~{data.eta_minutes ?? 1} min
            </span>
          </div>
        )}
      </div>

      {data?.tracking_active && loc && bbox ? (
        <>
          <div className="overflow-hidden rounded-xs border border-line bg-surface">
            <iframe
              title={`Live location of ${data.mechanic_name ?? "mechanic"}`}
              src={`https://www.openstreetmap.org/export/embed.html?bbox=${bbox}&layer=mapnik&marker=${loc.lat.toFixed(6)},${loc.lng.toFixed(6)}`}
              className="h-52 w-full border-0"
              loading="lazy"
            />
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-xs text-fg-tertiary">
            <span>
              GPS: {loc.lat.toFixed(5)}, {loc.lng.toFixed(5)} · Updated{" "}
              {new Date(loc.updated_at).toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit", second: "2-digit" })}
            </span>
            <a
              href={`https://www.google.com/maps?q=${loc.lat},${loc.lng}`}
              target="_blank"
              rel="noreferrer"
              className="font-semibold text-fg-accent underline"
            >
              Open in Maps →
            </a>
          </div>
        </>
      ) : (
        <p className="type-body-s text-fg-secondary">
          Waiting for mechanic check-in and first GPS fix…
        </p>
      )}
    </div>
  );
}
