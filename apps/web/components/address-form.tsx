"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import type { components } from "@groomygaadi/contracts/schema";
import {
  Button,
  Notice,
  TextField,
  checkBounded,
  checkOptionalMax,
  checkPincode,
  fieldErrors,
  focusFirstInvalid,
} from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { asProblem, describeProblem } from "@/lib/problem";

type Address = components["schemas"]["Address"];

type FieldKey = "label" | "line1" | "line2" | "landmark" | "pincode" | "access_notes" | "location";
type Errors = Partial<Record<FieldKey, string>>;

type Geo =
  | { kind: "none" }
  | { kind: "capturing" }
  | { kind: "captured"; lat: number; lng: number; accuracy: number }
  | { kind: "failed"; message: string };

const CAPTURE_REQUIRED = "Capture your location before saving. It helps the mechanic find your door.";

interface Props {
  address?: Address;
  onDone: () => void;
  onCancel: () => void;
}

/** Reads the device location once. Accuracy is kept so ops can judge the pin before dispatch. */
function captureLocation(onResult: (geo: Geo) => void) {
  if (!window.isSecureContext || !navigator.geolocation) {
    onResult({
      kind: "failed",
      message: "This browser can't share location here. Open the site over HTTPS, or use a device with location services.",
    });
    return;
  }
  onResult({ kind: "capturing" });
  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      if (coords.latitude === 0 && coords.longitude === 0) {
        onResult({ kind: "failed", message: "We got an empty location. Try again." });
        return;
      }
      onResult({
        kind: "captured",
        lat: coords.latitude,
        lng: coords.longitude,
        accuracy: Math.max(0, Math.round(coords.accuracy)),
      });
    },
    (err) => {
      const message =
        err.code === err.PERMISSION_DENIED
          ? "Location permission is off. Allow it for this site in your browser settings, then try again."
          : err.code === err.TIMEOUT
            ? "Finding your location took too long. Try again near a window or outdoors."
            : "We couldn't get your location. Try again.";
      onResult({ kind: "failed", message });
    },
    { enableHighAccuracy: true, timeout: 15000, maximumAge: 0 },
  );
}

export function AddressForm({ address, onDone, onCancel }: Props) {
  const router = useRouter();
  const [label, setLabel] = useState(address?.label ?? "");
  const [line1, setLine1] = useState(address?.line1 ?? "");
  const [line2, setLine2] = useState(address?.line2 ?? "");
  const [landmark, setLandmark] = useState(address?.landmark ?? "");
  const [pincode, setPincode] = useState(address?.pincode ?? "");
  const [accessNotes, setAccessNotes] = useState(address?.access_notes ?? "");
  const [makeDefault, setMakeDefault] = useState(false);
  const [geo, setGeo] = useState<Geo>({ kind: "none" });
  const [errors, setErrors] = useState<Errors>({});
  const [notice, setNotice] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const captured = geo.kind === "captured" ? geo : null;

  function clearError(key: FieldKey) {
    setErrors((prev) => (prev[key] ? { ...prev, [key]: undefined } : prev));
  }

  function validate(): Errors {
    return fieldErrors<FieldKey>({
      label: checkBounded(label, {
        required: true,
        max: 40,
        empty: "Use 1 to 40 characters, for example Home or Office.",
        tooLong: "Use 1 to 40 characters, for example Home or Office.",
      }),
      line1: checkBounded(line1, {
        required: true,
        max: 200,
        empty: "Enter the house or building and street.",
        tooLong: "Enter the house or building and street.",
      }),
      pincode: checkPincode(pincode),
      line2: checkOptionalMax(line2, 200, "Use at most 200 characters."),
      landmark: checkOptionalMax(landmark, 120, "Use at most 120 characters."),
      access_notes: checkOptionalMax(accessNotes, 500, "Use at most 500 characters."),
    });
  }

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const found = validate();
    setErrors(found);
    setNotice(null);
    if (Object.keys(found).length > 0) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    if (!address && !captured) {
      setNotice(CAPTURE_REQUIRED);
      return;
    }

    const common = {
      label: label.trim(),
      line1: line1.trim(),
      line2: line2.trim() || null,
      landmark: landmark.trim() || null,
      pincode: pincode.trim(),
      access_notes: accessNotes.trim() || null,
    };

    setBusy(true);
    try {
      // Create needs a captured location; edit only sends one when the user recaptured it.
      const result = address
        ? await browserApi.PATCH("/v1/me/addresses/{address_id}", {
            params: { path: { address_id: address.id } },
            body: {
              version: address.version,
              ...common,
              ...(captured
                ? {
                    location: { lat: captured.lat, lng: captured.lng },
                    geocode_source: "DEVICE_GPS" as const,
                    location_accuracy_m: captured.accuracy,
                  }
                : {}),
              ...(makeDefault ? { is_default: true } : {}),
            },
          })
        : captured
          ? await browserApi.POST("/v1/me/addresses", {
              body: {
                ...common,
                location: { lat: captured.lat, lng: captured.lng },
                geocode_source: "DEVICE_GPS",
                location_accuracy_m: captured.accuracy,
                is_default: makeDefault,
              },
            })
          : null;

      if (!result) {
        setNotice(CAPTURE_REQUIRED);
        return;
      }
      if (result.response.ok) {
        onDone();
        router.refresh();
        return;
      }

      const problem = asProblem(result.error);
      const serverErrors: Errors = {};
      for (const fe of problem.errors ?? []) {
        serverErrors[fe.field as FieldKey] = fe.message;
      }
      setErrors(serverErrors);
      if (Object.keys(serverErrors).length === 0) setNotice(describeProblem(problem));
      if (problem.code === "VERSION_CONFLICT") router.refresh();
    } catch {
      setNotice("We couldn't reach the server. Check your connection and try again.");
    } finally {
      setBusy(false);
    }
  }

  const locationSummary = captured
    ? `Location captured. About ${captured.accuracy} m accuracy.`
    : address
      ? "Your saved location is kept unless you update it."
      : "Location not captured yet. It is required to save.";

  return (
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-6 border border-line bg-surface p-5">
      <h2 className="type-title-m">{address ? "Edit address" : "Add an address"}</h2>

      <div className="grid gap-5 lg:grid-cols-2">
        <TextField
          label="Label"
          hint="For example Home or Office."
          maxLength={40}
          value={label}
          onChange={(e) => {
            setLabel(e.target.value);
            clearError("label");
          }}
          check={(value) =>
            checkBounded(value, {
              required: true,
              max: 40,
              empty: "Use 1 to 40 characters, for example Home or Office.",
              tooLong: "Use 1 to 40 characters, for example Home or Office.",
            })
          }
          error={errors.label}
        />
        <TextField
          label="Pincode"
          inputMode="numeric"
          autoComplete="postal-code"
          maxLength={6}
          value={pincode}
          onChange={(e) => {
            setPincode(e.target.value.replace(/\D/g, "").slice(0, 6));
            clearError("pincode");
          }}
          check={checkPincode}
          error={errors.pincode}
        />
        <div className="lg:col-span-2">
          <TextField
            label="Address line 1"
            hint="Flat or house number, building and street."
            maxLength={200}
            autoComplete="address-line1"
            value={line1}
            onChange={(e) => {
              setLine1(e.target.value);
              clearError("line1");
            }}
            check={(value) =>
              checkBounded(value, {
                required: true,
                max: 200,
                empty: "Enter the house or building and street.",
                tooLong: "Enter the house or building and street.",
              })
            }
            error={errors.line1}
          />
        </div>
        <TextField
          label="Address line 2"
          optional
          maxLength={200}
          autoComplete="address-line2"
          value={line2}
          onChange={(e) => {
            setLine2(e.target.value);
            clearError("line2");
          }}
          check={(value) => checkOptionalMax(value, 200, "Use at most 200 characters.")}
          error={errors.line2}
        />
        <TextField
          label="Landmark"
          optional
          maxLength={120}
          value={landmark}
          onChange={(e) => {
            setLandmark(e.target.value);
            clearError("landmark");
          }}
          check={(value) => checkOptionalMax(value, 120, "Use at most 120 characters.")}
          error={errors.landmark}
        />
        <div className="lg:col-span-2">
          <TextField
            label="Access notes"
            optional
            maxLength={500}
            hint="Gate, parking or society instructions for the mechanic."
            value={accessNotes}
            onChange={(e) => {
              setAccessNotes(e.target.value);
              clearError("access_notes");
            }}
            check={(value) => checkOptionalMax(value, 500, "Use at most 500 characters.")}
            error={errors.access_notes}
          />
        </div>
      </div>

      <fieldset className="flex flex-col gap-3 border border-line p-4">
        <legend className="type-body-s px-1 font-semibold text-fg">Location</legend>
        <p className="type-body-s text-fg-secondary">{locationSummary}</p>
        {errors.location ? <p className="type-body-s text-fg-critical">✕ {errors.location}</p> : null}
        {geo.kind === "failed" ? <Notice tone="critical">{geo.message}</Notice> : null}
        <div>
          <Button
            type="button"
            variant="secondary"
            size="m"
            loading={geo.kind === "capturing"}
            onClick={() => captureLocation(setGeo)}
          >
            {address ? "Update my location" : "Use my current location"}
          </Button>
        </div>
        <p className="type-caption text-fg-tertiary">Stored with this address so the mechanic can find the entrance.</p>
      </fieldset>

      {!address?.is_default ? (
        <label className="flex min-h-11 items-center gap-3 type-body-s text-fg">
          <input
            type="checkbox"
            checked={makeDefault}
            onChange={(e) => setMakeDefault(e.target.checked)}
            className="h-5 w-5 accent-accent"
          />
          Use as my default address
        </label>
      ) : null}

      {notice ? <Notice tone="critical">{notice}</Notice> : null}

      <div className="flex flex-wrap gap-3">
        <Button type="submit" size="l" loading={busy}>
          {address ? "Save address" : "Add address"}
        </Button>
        <Button type="button" variant="secondary" size="l" onClick={onCancel} disabled={busy}>
          Cancel
        </Button>
      </div>
    </form>
  );
}
