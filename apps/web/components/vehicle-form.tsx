"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import type { components } from "@groomygaadi/contracts/schema";
import { Button, Notice, SelectField, TextField } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { FUEL_LABEL, FUEL_TYPES, TRANSMISSIONS, TRANSMISSION_LABEL, type FuelType, type Transmission } from "@/lib/labels";
import { asProblem, describeProblem } from "@/lib/problem";
import { MakeModelSelect, type MakeModelValue } from "./make-model-select";

type Vehicle = components["schemas"]["Vehicle"];

type FieldKey = "model_id" | "registration_number" | "fuel_type" | "transmission" | "manufacture_year" | "odometer_km" | "colour" | "nickname" | "variant";
type Errors = Partial<Record<FieldKey, string>>;

interface Props {
  vehicle?: Vehicle;
  onDone: () => void;
  onCancel: () => void;
}

/**
 * Add or edit a vehicle. Editing keeps the model fixed (remove and re-add to change it), so the
 * make/model pair never has to be reconstructed from the vehicle record.
 */
export function VehicleForm({ vehicle, onDone, onCancel }: Props) {
  const router = useRouter();
  const editing = vehicle !== undefined;

  const [car, setCar] = useState<MakeModelValue>({ makeId: "", modelId: "" });
  const [registration, setRegistration] = useState(vehicle?.registration_number ?? "");
  const [fuel, setFuel] = useState<FuelType | "">(vehicle?.fuel_type ?? "");
  const [transmission, setTransmission] = useState<Transmission | "">(vehicle?.transmission ?? "");
  const [variant, setVariant] = useState(vehicle?.variant ?? "");
  const [year, setYear] = useState(vehicle?.manufacture_year?.toString() ?? "");
  const [odometer, setOdometer] = useState(vehicle?.odometer_km?.toString() ?? "");
  const [colour, setColour] = useState(vehicle?.colour ?? "");
  const [nickname, setNickname] = useState(vehicle?.nickname ?? "");
  const [errors, setErrors] = useState<Errors>({});
  const [notice, setNotice] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  function validate(): Errors {
    const next: Errors = {};
    const reg = registration.trim();
    if (reg.length < 4 || reg.length > 20) next.registration_number = "Enter the registration number as on the plate (4 to 20 characters).";
    if (!fuel) next.fuel_type = "Choose the fuel type.";
    if (!transmission) next.transmission = "Choose the transmission.";
    if (!editing && !car.modelId) next.model_id = "Choose the make and model.";
    if (year && !(Number.isInteger(Number(year)) && Number(year) >= 1980 && Number(year) <= 2100)) {
      next.manufacture_year = "Enter a year between 1980 and 2100.";
    }
    if (odometer && !(Number.isInteger(Number(odometer)) && Number(odometer) >= 0 && Number(odometer) <= 2000000)) {
      next.odometer_km = "Enter kilometres between 0 and 2,000,000.";
    }
    return next;
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validate();
    setErrors(found);
    setNotice(null);
    // validate() reports every problem above; these guards also narrow the types for the request body.
    if (Object.keys(found).length > 0 || !fuel || !transmission) return;

    const optional = {
      variant: variant.trim() || null,
      manufacture_year: year ? Number(year) : null,
      odometer_km: odometer ? Number(odometer) : null,
      colour: colour.trim() || null,
      nickname: nickname.trim() || null,
    };

    setBusy(true);
    try {
      const result = vehicle
        ? await browserApi.PATCH("/v1/me/vehicles/{vehicle_id}", {
            params: { path: { vehicle_id: vehicle.id } },
            body: {
              version: vehicle.version,
              registration_number: registration.trim(),
              fuel_type: fuel,
              transmission,
              ...optional,
            },
          })
        : await browserApi.POST("/v1/me/vehicles", {
            body: {
              model_id: car.modelId,
              registration_number: registration.trim(),
              fuel_type: fuel,
              transmission,
              ...optional,
            },
          });

      if (result.response.ok) {
        onDone();
        router.refresh();
        return;
      }
      const problem = asProblem(result.error);
      const fieldErrors: Errors = {};
      for (const fe of problem.errors ?? []) {
        fieldErrors[fe.field as FieldKey] = fe.message;
      }
      setErrors(fieldErrors);
      if (Object.keys(fieldErrors).length === 0) setNotice(describeProblem(problem));
      // A stale version means the list is out of date, so refresh the data behind the form.
      if (problem.code === "VERSION_CONFLICT") router.refresh();
    } catch {
      setNotice("We couldn't reach the server. Check your connection and try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-6 border border-line bg-surface p-5">
      <h2 className="type-title-m">{editing ? "Edit vehicle" : "Add a vehicle"}</h2>

      {editing ? (
        <div className="flex flex-col gap-1">
          <p className="type-body-s font-semibold text-fg">Model</p>
          <p className="type-body text-fg">
            {vehicle.make_name} {vehicle.model_name}
          </p>
          <p className="type-caption text-fg-tertiary">To change the model, remove this vehicle and add it again.</p>
        </div>
      ) : (
        <div className="flex flex-col gap-2">
          <MakeModelSelect value={car} onChange={setCar} />
          {errors.model_id ? <p className="type-body-s text-fg-critical">✕ {errors.model_id}</p> : null}
        </div>
      )}

      <div className="grid gap-5 sm:grid-cols-2">
        <TextField
          label="Registration number"
          autoCapitalize="characters"
          spellCheck={false}
          placeholder="KA 05 MN 1234"
          hint="As printed on the number plate."
          value={registration}
          onChange={(e) => setRegistration(e.target.value)}
          error={errors.registration_number}
        />
        <TextField
          label="Nickname"
          optional
          maxLength={60}
          value={nickname}
          onChange={(e) => setNickname(e.target.value)}
          error={errors.nickname}
        />
        <SelectField
          label="Fuel type"
          value={fuel}
          onChange={(e) => setFuel(e.target.value as FuelType | "")}
          error={errors.fuel_type}
        >
          <option value="">Choose fuel type</option>
          {FUEL_TYPES.map((f) => (
            <option key={f} value={f}>
              {FUEL_LABEL[f]}
            </option>
          ))}
        </SelectField>
        <SelectField
          label="Transmission"
          value={transmission}
          onChange={(e) => setTransmission(e.target.value as Transmission | "")}
          error={errors.transmission}
        >
          <option value="">Choose transmission</option>
          {TRANSMISSIONS.map((t) => (
            <option key={t} value={t}>
              {TRANSMISSION_LABEL[t]}
            </option>
          ))}
        </SelectField>
        <TextField
          label="Manufacture year"
          optional
          inputMode="numeric"
          maxLength={4}
          value={year}
          onChange={(e) => setYear(e.target.value.replace(/\D/g, ""))}
          error={errors.manufacture_year}
        />
        <TextField
          label="Odometer (km)"
          optional
          inputMode="numeric"
          maxLength={7}
          value={odometer}
          onChange={(e) => setOdometer(e.target.value.replace(/\D/g, ""))}
          error={errors.odometer_km}
        />
        <TextField
          label="Colour"
          optional
          maxLength={40}
          value={colour}
          onChange={(e) => setColour(e.target.value)}
          error={errors.colour}
        />
        <TextField
          label="Variant"
          optional
          maxLength={80}
          value={variant}
          onChange={(e) => setVariant(e.target.value)}
          error={errors.variant}
        />
      </div>

      {notice ? <Notice tone="critical">{notice}</Notice> : null}

      <div className="flex flex-wrap gap-3">
        <Button type="submit" size="l" loading={busy}>
          {editing ? "Save vehicle" : "Add vehicle"}
        </Button>
        <Button type="button" variant="secondary" size="l" onClick={onCancel} disabled={busy}>
          Cancel
        </Button>
      </div>
    </form>
  );
}
