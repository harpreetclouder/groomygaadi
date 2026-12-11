"use client";

import { useCallback, useEffect, useState } from "react";
import { Button } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface OpsBooking {
  id: string;
  ref: string;
  stage: string;
  slot_start: string;
  slot_end: string;
  quoted_total_paise: number;
  zone_id: string;
  created_at: string;
}

function formatINR(paise: number) {
  return `₹${Math.round(paise / 100).toLocaleString("en-IN")}`;
}

function formatSlot(start: string, end: string) {
  const s = new Date(start);
  const e = new Date(end);
  const date = s.toLocaleDateString("en-IN", { day: "numeric", month: "short" });
  const t1 = s.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" });
  const t2 = e.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" });
  return `${date} · ${t1}–${t2}`;
}

export function DispatchBoard() {
  const [bookings, setBookings] = useState<OpsBooking[]>([]);
  const [loading, setLoading] = useState(true);
  const [authRequired, setAuthRequired] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [mechanicId, setMechanicId] = useState("");
  const [assigningId, setAssigningId] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const loadBookings = useCallback(async () => {
    setLoading(true);
    setError(null);
    setAuthRequired(false);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/bookings`, { credentials: "include" });
      if (res.status === 401 || res.status === 403) {
        setAuthRequired(true);
        setBookings([]);
        return;
      }
      if (!res.ok) {
        const body = (await res.json().catch(() => null)) as { detail?: string } | null;
        throw new Error(body?.detail ?? `Failed to load bookings (${res.status})`);
      }
      const data = (await res.json()) as { items?: OpsBooking[] };
      setBookings(data.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load ops bookings.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadBookings();
  }, [loadBookings]);

  async function assignMechanic(bookingId: string) {
    const trimmed = mechanicId.trim();
    if (!trimmed) {
      setError("Enter a mechanic UUID before assigning.");
      return;
    }
    setAssigningId(bookingId);
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/bookings/${bookingId}/assign`, {
        method: "POST",
        credentials: "include",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": crypto.randomUUID(),
        },
        body: JSON.stringify({ mechanic_id: trimmed }),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string; status?: string } | null;
      if (!res.ok) {
        throw new Error(body?.detail ?? `Assignment failed (${res.status})`);
      }
      setNotice(`Assigned mechanic to booking (${body?.status ?? "PENDING_ACCEPTANCE"}).`);
      await loadBookings();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to assign mechanic.");
    } finally {
      setAssigningId(null);
    }
  }

  return (
    <section id="bookings" className="rounded-sm border border-line bg-surface p-4">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line-subtle pb-3">
        <div>
          <p className="type-label text-fg-accent">S2-07 · Live Dispatch Queue</p>
          <h2 className="mt-0.5 type-title-s font-semibold text-fg">
            Bookings &amp; Mechanic Assignment
          </h2>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="w-64">
            <input
              type="text"
              aria-label="Mechanic UUID"
              placeholder="Mechanic UUID for assignment"
              value={mechanicId}
              onChange={(e) => setMechanicId(e.target.value)}
              className="w-full rounded-sm border border-line bg-surface-sunken px-3 py-1.5 font-mono text-xs text-fg placeholder:text-fg-tertiary focus:border-fg-accent focus:outline-none"
            />
          </div>
          <Button type="button" variant="secondary" onClick={() => void loadBookings()} disabled={loading}>
            {loading ? "Refreshing..." : "Refresh"}
          </Button>
        </div>
      </div>

      {notice && (
        <p role="status" className="mt-3 rounded-xs border border-success/40 bg-surface-sunken px-3 py-2 type-body-s text-fg">
          {notice}
        </p>
      )}
      {error && (
        <p role="alert" className="mt-3 rounded-xs border border-danger/40 bg-surface-sunken px-3 py-2 type-body-s text-danger">
          {error}
        </p>
      )}

      {authRequired ? (
        <div className="mt-3 rounded-xs border border-line bg-surface-sunken p-4">
          <p className="type-body-s font-medium text-fg">Staff session required</p>
          <p className="mt-1 type-body-s text-fg-secondary">
            Sign in with a <code className="font-mono">STAFF</code> audience session against{" "}
            <code className="font-mono">{API_BASE}/v1/auth/otp/verify</code> to view and dispatch live bookings.
          </p>
        </div>
      ) : loading ? (
        <p className="mt-4 type-body-s text-fg-secondary">Loading live bookings...</p>
      ) : bookings.length === 0 ? (
        <p className="mt-4 type-body-s text-fg-secondary">No bookings in queue yet.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full border-collapse text-left type-body-s">
            <thead>
              <tr className="border-b border-line-subtle type-label text-fg-tertiary">
                <th className="py-2 pr-3">Ref</th>
                <th className="py-2 pr-3">Stage</th>
                <th className="py-2 pr-3">Slot (IST)</th>
                <th className="py-2 pr-3 text-right">Quoted</th>
                <th className="py-2 text-right">Dispatch</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line-subtle">
              {bookings.map((b) => (
                <tr key={b.id}>
                  <td className="py-2.5 pr-3 font-mono text-fg">{b.ref}</td>
                  <td className="py-2.5 pr-3">
                    <span className="rounded-xs border border-line bg-surface-sunken px-2 py-0.5 type-label text-fg-secondary">
                      {b.stage}
                    </span>
                  </td>
                  <td className="py-2.5 pr-3 font-mono text-fg-secondary">
                    {formatSlot(b.slot_start, b.slot_end)}
                  </td>
                  <td className="py-2.5 pr-3 text-right font-mono tabular-nums text-fg">
                    {formatINR(b.quoted_total_paise)}
                  </td>
                  <td className="py-2.5 text-right">
                    <Button
                      type="button"
                      variant="primary"
                      disabled={assigningId === b.id}
                      onClick={() => void assignMechanic(b.id)}
                    >
                      {assigningId === b.id ? "Assigning..." : "Assign"}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
