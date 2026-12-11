"use client";

import { useCallback, useEffect, useState } from "react";
import { Button } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface OpsEscalation {
  id: string;
  type: string;
  status: "OPEN" | "ACKNOWLEDGED" | "RESOLVED";
  booking_id?: string;
  created_at: string;
}

export function EscalationsQueue() {
  const [items, setItems] = useState<OpsEscalation[]>([]);
  const [loading, setLoading] = useState(true);
  const [authRequired, setAuthRequired] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    setAuthRequired(false);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/escalations`, { credentials: "include" });
      if (res.status === 401 || res.status === 403) {
        setAuthRequired(true);
        setItems([]);
        return;
      }
      if (!res.ok) throw new Error(`Failed to load escalations (${res.status})`);
      const data = (await res.json()) as { items?: OpsEscalation[] };
      setItems(data.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load escalations.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function act(id: string, action: "acknowledge" | "resolve") {
    setBusyId(id);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/escalations/${id}/${action}`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({}),
      });
      if (!res.ok) throw new Error(`Action ${action} failed (${res.status})`);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : `Failed to ${action} escalation.`);
    } finally {
      setBusyId(null);
    }
  }

  return (
    <section id="escalations" className="rounded-sm border border-line bg-surface p-4">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line-subtle pb-3">
        <div>
          <p className="type-label text-fg-accent">S4-04 · Incident Queue</p>
          <h2 className="mt-0.5 type-title-s font-semibold text-fg">Escalations</h2>
        </div>
        <Button type="button" variant="secondary" onClick={() => void load()} disabled={loading}>
          {loading ? "Refreshing..." : "Refresh"}
        </Button>
      </div>

      {error && (
        <p role="alert" className="mt-3 rounded-xs border border-danger/40 bg-surface-sunken px-3 py-2 type-body-s text-danger">
          {error}
        </p>
      )}

      {authRequired ? (
        <p className="mt-3 type-body-s text-fg-secondary">
          Sign in with a <code className="font-mono">STAFF</code> session to triage escalations.
        </p>
      ) : loading ? (
        <p className="mt-3 type-body-s text-fg-secondary">Loading escalations...</p>
      ) : items.length === 0 ? (
        <p className="mt-3 type-body-s text-fg-secondary">No open escalations.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full border-collapse text-left type-body-s">
            <thead>
              <tr className="border-b border-line-subtle type-label text-fg-tertiary">
                <th className="py-2 pr-3">Type</th>
                <th className="py-2 pr-3">Status</th>
                <th className="py-2 pr-3">Created</th>
                <th className="py-2 text-right">Action</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line-subtle">
              {items.map((esc) => (
                <tr key={esc.id}>
                  <td className="py-2.5 pr-3 font-mono text-fg">{esc.type}</td>
                  <td className="py-2.5 pr-3">
                    <span className="rounded-xs border border-line bg-surface-sunken px-2 py-0.5 type-label text-fg-secondary">
                      {esc.status}
                    </span>
                  </td>
                  <td className="py-2.5 pr-3 font-mono text-fg-secondary">
                    {new Date(esc.created_at).toLocaleString("en-IN", { dateStyle: "short", timeStyle: "short" })}
                  </td>
                  <td className="py-2.5 text-right">
                    <div className="inline-flex gap-2">
                      {esc.status === "OPEN" && (
                        <Button
                          type="button"
                          variant="secondary"
                          disabled={busyId === esc.id}
                          onClick={() => void act(esc.id, "acknowledge")}
                        >
                          Ack
                        </Button>
                      )}
                      {esc.status !== "RESOLVED" && (
                        <Button
                          type="button"
                          variant="primary"
                          disabled={busyId === esc.id}
                          onClick={() => void act(esc.id, "resolve")}
                        >
                          Resolve
                        </Button>
                      )}
                    </div>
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
