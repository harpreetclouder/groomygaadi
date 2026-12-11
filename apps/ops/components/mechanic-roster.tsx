"use client";

import { useCallback, useEffect, useState } from "react";
import { Button } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface OpsMechanic {
  id: string;
  user_id: string;
  employee_code?: string;
  verification_status: string;
  availability: string;
  created_at: string;
}

export function MechanicRoster() {
  const [mechanics, setMechanics] = useState<OpsMechanic[]>([]);
  const [loading, setLoading] = useState(true);
  const [authRequired, setAuthRequired] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    setAuthRequired(false);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/mechanics`, { credentials: "include" });
      if (res.status === 401 || res.status === 403) {
        setAuthRequired(true);
        setMechanics([]);
        return;
      }
      if (!res.ok) {
        throw new Error(`Failed to load mechanics (${res.status})`);
      }
      const data = (await res.json()) as { items?: OpsMechanic[] };
      setMechanics(data.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load mechanic roster.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function verify(mechanicId: string) {
    setBusyId(mechanicId);
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/ops/mechanics/${mechanicId}/verify`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ status: "VERIFIED" }),
      });
      if (!res.ok) {
        throw new Error(`Verification failed (${res.status})`);
      }
      setNotice("Mechanic marked VERIFIED.");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to verify mechanic.");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <section id="roster" className="rounded-sm border border-line bg-surface p-4">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line-subtle pb-3">
        <div>
          <p className="type-label text-fg-accent">S3-02 · Partner Roster</p>
          <h2 className="mt-0.5 type-title-s font-semibold text-fg">Mechanics &amp; Verification</h2>
        </div>
        <Button type="button" variant="secondary" onClick={() => void load()} disabled={loading}>
          {loading ? "Refreshing..." : "Refresh"}
        </Button>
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
        <p className="mt-3 type-body-s text-fg-secondary">
          Sign in with a <code className="font-mono">STAFF</code> session to manage the mechanic roster.
        </p>
      ) : loading ? (
        <p className="mt-3 type-body-s text-fg-secondary">Loading mechanics...</p>
      ) : mechanics.length === 0 ? (
        <p className="mt-3 type-body-s text-fg-secondary">No mechanics registered yet.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full border-collapse text-left type-body-s">
            <thead>
              <tr className="border-b border-line-subtle type-label text-fg-tertiary">
                <th className="py-2 pr-3">Code / ID</th>
                <th className="py-2 pr-3">Verification</th>
                <th className="py-2 pr-3">Availability</th>
                <th className="py-2 text-right">Action</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line-subtle">
              {mechanics.map((m) => (
                <tr key={m.id}>
                  <td className="py-2.5 pr-3 font-mono text-fg">
                    {m.employee_code ?? m.id.slice(0, 8)}
                  </td>
                  <td className="py-2.5 pr-3">
                    <span className="rounded-xs border border-line bg-surface-sunken px-2 py-0.5 type-label text-fg-secondary">
                      {m.verification_status}
                    </span>
                  </td>
                  <td className="py-2.5 pr-3 font-mono text-fg-secondary">{m.availability}</td>
                  <td className="py-2.5 text-right">
                    {m.verification_status !== "VERIFIED" ? (
                      <Button
                        type="button"
                        variant="primary"
                        disabled={busyId === m.id}
                        onClick={() => void verify(m.id)}
                      >
                        {busyId === m.id ? "Verifying..." : "Verify"}
                      </Button>
                    ) : (
                      <span className="type-label text-fg-tertiary">Verified</span>
                    )}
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
