"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import type { components } from "@groomygaadi/contracts/schema";
import { Button, Notice } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { FUEL_LABEL, SEGMENT_LABEL, TRANSMISSION_LABEL, type FuelType, type Transmission } from "@/lib/labels";
import { VehicleForm } from "./vehicle-form";

type Vehicle = components["schemas"]["Vehicle"];

/** `null` closed · `"new"` add · a vehicle = edit that vehicle. */
type Editing = null | "new" | Vehicle;

export function VehiclesManager({ vehicles }: { vehicles: Vehicle[] }) {
  const router = useRouter();
  const [editing, setEditing] = useState<Editing>(null);
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function remove(id: string) {
    setError(null);
    setBusyId(id);
    try {
      const { response } = await browserApi.DELETE("/v1/me/vehicles/{vehicle_id}", {
        params: { path: { vehicle_id: id } },
      });
      if (response.ok || response.status === 404) {
        setConfirmId(null);
        router.refresh();
      } else {
        setError("We couldn't remove this vehicle. Try again.");
      }
    } catch {
      setError("We couldn't reach the server. Check your connection and try again.");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="type-display-s">Vehicles</h1>
        {editing === null ? (
          <Button variant="secondary" size="m" onClick={() => setEditing("new")}>
            Add vehicle
          </Button>
        ) : null}
      </header>

      {editing !== null ? (
        <VehicleForm
          key={editing === "new" ? "new" : editing.id}
          vehicle={editing === "new" ? undefined : editing}
          onCancel={() => setEditing(null)}
          onDone={() => setEditing(null)}
        />
      ) : null}

      {error ? <Notice tone="critical">{error}</Notice> : null}

      {vehicles.length === 0 && editing === null ? (
        <Notice>No vehicles saved yet. Save the car you service most often.</Notice>
      ) : null}

      {vehicles.length > 0 ? (
        <ul className="border-t border-line">
          {vehicles.map((v) => {
            const name = v.nickname ?? `${v.make_name} ${v.model_name}`;
            const busy = busyId === v.id;
            return (
              <li key={v.id} className="flex flex-col gap-3 border-b border-line py-5 md:flex-row md:items-start md:justify-between">
                <div className="flex flex-col gap-1">
                  <h2 className="type-title-s">{name}</h2>
                  <p className="type-body-s text-fg-secondary">
                    {v.make_name} {v.model_name}
                    {v.variant ? ` · ${v.variant}` : ""}
                  </p>
                  <p className="type-readout-m mt-1 text-fg">{v.registration_number}</p>
                  <p className="type-caption text-fg-tertiary">
                    {FUEL_LABEL[v.fuel_type as FuelType]} · {TRANSMISSION_LABEL[v.transmission as Transmission]} ·{" "}
                    {SEGMENT_LABEL[v.segment]}
                    {v.manufacture_year ? ` · ${v.manufacture_year}` : ""}
                  </p>
                </div>

                {confirmId === v.id ? (
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="type-body-s text-fg">Remove this vehicle from your account?</p>
                    <Button variant="destructive" size="s" loading={busy} onClick={() => void remove(v.id)}>
                      Remove
                    </Button>
                    <Button variant="secondary" size="s" disabled={busy} onClick={() => setConfirmId(null)}>
                      Keep
                    </Button>
                  </div>
                ) : (
                  <div className="flex gap-2">
                    <Button variant="secondary" size="s" disabled={editing !== null} onClick={() => setEditing(v)}>
                      Edit
                    </Button>
                    <Button variant="ghost" size="s" disabled={editing !== null} onClick={() => setConfirmId(v.id)}>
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
