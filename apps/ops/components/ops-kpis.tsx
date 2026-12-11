"use client";

import { useEffect, useState } from "react";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface DashboardKPIs {
  bookings_total: number;
  bookings_confirmed: number;
  bookings_assigned: number;
  mechanics_verified: number;
  mechanics_available: number;
  zones_active: number;
}

const METRICS: { key: keyof DashboardKPIs; label: string }[] = [
  { key: "bookings_total", label: "Total Bookings" },
  { key: "bookings_confirmed", label: "Confirmed" },
  { key: "bookings_assigned", label: "Assigned" },
  { key: "mechanics_verified", label: "Verified Mechanics" },
  { key: "mechanics_available", label: "Available Now" },
  { key: "zones_active", label: "Active Zones" },
];

export function OpsKPIs() {
  const [data, setData] = useState<DashboardKPIs | null>(null);

  useEffect(() => {
    let active = true;
    fetch(`${API_BASE}/v1/ops/dashboard`, { credentials: "include" })
      .then((res) => (res.ok ? (res.json() as Promise<DashboardKPIs>) : null))
      .then((json) => {
        if (active && json) setData(json);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, []);

  return (
    <section aria-label="Operational KPIs" className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
      {METRICS.map((m) => (
        <div key={m.key} className="rounded-sm border border-line bg-surface px-3.5 py-3">
          <p className="type-label text-fg-tertiary">{m.label}</p>
          <p className="mt-1 font-mono text-xl font-semibold tabular-nums text-fg">
            {data ? data[m.key] : "—"}
          </p>
        </div>
      ))}
    </section>
  );
}
