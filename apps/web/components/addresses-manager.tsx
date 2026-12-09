"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import type { components } from "@groomygaadi/contracts/schema";
import { Button, Notice } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { asProblem, describeProblem } from "@/lib/problem";
import { AddressForm } from "./address-form";

type Address = components["schemas"]["Address"];

/** Mirrors the API limit on active addresses per customer (services/api/internal/addresses). */
const MAX_ADDRESSES = 10;
const NETWORK_ERROR = "We couldn't reach the server. Check your connection and try again.";

function locationText(a: Address): string {
  if (a.geocode_source !== "DEVICE_GPS") return "Location pinned manually";
  return a.location_accuracy_m != null
    ? `Location from this device, about ${a.location_accuracy_m} m accuracy`
    : "Location from this device";
}

export function AddressesManager({ addresses }: { addresses: Address[] }) {
  const router = useRouter();
  const [editing, setEditing] = useState<null | "new" | Address>(null);
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const atLimit = addresses.length >= MAX_ADDRESSES;

  async function makeDefault(a: Address) {
    setError(null);
    setBusyId(a.id);
    try {
      const { response, error: err } = await browserApi.PATCH("/v1/me/addresses/{address_id}", {
        params: { path: { address_id: a.id } },
        body: { version: a.version, is_default: true },
      });
      if (response.ok) {
        router.refresh();
      } else {
        const problem = asProblem(err);
        setError(describeProblem(problem));
        if (problem.code === "VERSION_CONFLICT") router.refresh();
      }
    } catch {
      setError(NETWORK_ERROR);
    } finally {
      setBusyId(null);
    }
  }

  async function remove(id: string) {
    setError(null);
    setBusyId(id);
    try {
      const { response } = await browserApi.DELETE("/v1/me/addresses/{address_id}", {
        params: { path: { address_id: id } },
      });
      if (response.ok || response.status === 404) {
        setConfirmId(null);
        router.refresh();
      } else {
        setError("We couldn't remove this address. Try again.");
      }
    } catch {
      setError(NETWORK_ERROR);
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="type-display-s">Addresses</h1>
        {editing === null && !atLimit ? (
          <Button variant="secondary" size="m" onClick={() => setEditing("new")}>
            Add address
          </Button>
        ) : null}
      </header>

      {editing !== null ? (
        <AddressForm
          key={editing === "new" ? "new" : editing.id}
          address={editing === "new" ? undefined : editing}
          onCancel={() => setEditing(null)}
          onDone={() => setEditing(null)}
        />
      ) : null}

      {atLimit && editing === null ? (
        <Notice>You can save up to {MAX_ADDRESSES} addresses. Remove one to add another.</Notice>
      ) : null}
      {error ? <Notice tone="critical">{error}</Notice> : null}

      {addresses.length === 0 && editing === null ? (
        <Notice>No saved addresses yet. Add the place you usually want the car serviced.</Notice>
      ) : null}

      {addresses.length > 0 ? (
        <ul className="border-t border-line">
          {addresses.map((a) => {
            const busy = busyId === a.id;
            return (
              <li key={a.id} className="flex flex-col gap-3 border-b border-line py-5">
                <div className="flex flex-wrap items-center gap-3">
                  <h2 className="type-title-s">{a.label}</h2>
                  {a.is_default ? (
                    <span className="type-label border border-status-active-border bg-status-active-bg px-1.5 py-0.5 text-status-active-fg">
                      Default
                    </span>
                  ) : null}
                </div>
                <p className="type-body">
                  {a.line1}
                  {a.line2 ? `, ${a.line2}` : ""}
                </p>
                <p className="type-body-s text-fg-secondary">
                  {a.landmark ? `Near ${a.landmark} · ` : ""}
                  <span className="numeric">{a.pincode}</span>
                </p>
                {a.access_notes ? <p className="type-body-s text-fg-secondary">Access: {a.access_notes}</p> : null}
                <p className="type-caption text-fg-tertiary">{locationText(a)}</p>

                {confirmId === a.id ? (
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="type-body-s text-fg">Remove this address?</p>
                    <Button variant="destructive" size="s" loading={busy} onClick={() => void remove(a.id)}>
                      Remove
                    </Button>
                    <Button variant="secondary" size="s" disabled={busy} onClick={() => setConfirmId(null)}>
                      Keep
                    </Button>
                  </div>
                ) : (
                  <div className="flex flex-wrap gap-2">
                    {!a.is_default ? (
                      <Button variant="secondary" size="s" loading={busy} disabled={editing !== null} onClick={() => void makeDefault(a)}>
                        Make default
                      </Button>
                    ) : null}
                    <Button variant="secondary" size="s" disabled={editing !== null} onClick={() => setEditing(a)}>
                      Edit
                    </Button>
                    <Button variant="ghost" size="s" disabled={editing !== null} onClick={() => setConfirmId(a.id)}>
                      Remove
                    </Button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      ) : null}
    </div>
  );
}
