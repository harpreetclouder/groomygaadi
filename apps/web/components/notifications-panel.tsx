"use client";

import { useCallback, useEffect, useState } from "react";
import { Button } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface NotificationItem {
  id: string;
  template_key: string;
  status: string;
  created_at: string;
}

interface ConsentItem {
  channel: string;
  purpose: string;
  granted: boolean;
}

export function NotificationsPanel() {
  const [notifs, setNotifs] = useState<NotificationItem[]>([]);
  const [consents, setConsents] = useState<ConsentItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [nRes, cRes] = await Promise.all([
        fetch(`${API_BASE}/v1/me/notifications`, { credentials: "include" }),
        fetch(`${API_BASE}/v1/me/consents`, { credentials: "include" }),
      ]);
      if (nRes.ok) {
        const d = (await nRes.json()) as { items?: NotificationItem[] };
        setNotifs(d.items ?? []);
      }
      if (cRes.ok) {
        const d = (await cRes.json()) as { items?: ConsentItem[] };
        setConsents(d.items ?? []);
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function toggleWhatsApp(granted: boolean) {
    setBusy(true);
    try {
      await fetch(`${API_BASE}/v1/me/consents`, {
        method: "PUT",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          channel: "WHATSAPP",
          purpose: "TRANSACTIONAL",
          granted,
          text_version: "v1",
        }),
      });
      await load();
    } finally {
      setBusy(false);
    }
  }

  const waGranted = consents.find((c) => c.channel === "WHATSAPP" && c.purpose === "TRANSACTIONAL")?.granted ?? false;

  return (
    <div className="flex flex-col gap-6">
      <section className="rounded-sm border border-line bg-surface p-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="type-title-s font-semibold text-fg">Communication Consents (DPDP)</h2>
            <p className="mt-1 type-body-s text-fg-secondary">
              WhatsApp transactional updates for booking confirmations and mechanic arrival.
            </p>
          </div>
          <Button type="button" variant={waGranted ? "secondary" : "primary"} disabled={busy} onClick={() => void toggleWhatsApp(!waGranted)}>
            {waGranted ? "Disable WhatsApp Updates" : "Enable WhatsApp Updates"}
          </Button>
        </div>
      </section>

      <section className="rounded-sm border border-line bg-surface p-5">
        <h2 className="type-title-s font-semibold text-fg">Recent Notifications</h2>
        {loading ? (
          <p className="mt-3 type-body-s text-fg-secondary">Loading notifications...</p>
        ) : notifs.length === 0 ? (
          <p className="mt-3 type-body-s text-fg-secondary">No notifications yet.</p>
        ) : (
          <ul className="mt-3 divide-y divide-line-subtle">
            {notifs.map((n) => (
              <li key={n.id} className="flex items-center justify-between py-2.5 type-body-s">
                <span className="font-mono text-fg">{n.template_key}</span>
                <span className="font-mono text-xs text-fg-tertiary">
                  {new Date(n.created_at).toLocaleString("en-IN", { dateStyle: "short", timeStyle: "short" })}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
