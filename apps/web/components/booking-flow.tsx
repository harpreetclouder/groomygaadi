"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Button, Notice, Skeleton, StatusChip } from "@groomygaadi/ui";
import { formatPaise } from "@/lib/money";

type ServiceItem = {
  id: string;
  name: string;
  starting_price_paise?: number | null;
  duration_minutes: number;
};

type VehicleItem = {
  id: string;
  registration_number: string;
  nickname?: string | null;
};

type AddressItem = {
  id: string;
  label: string;
  line1: string;
  pincode: string;
  location: { lat: number; lng: number };
};

type SlotOption = {
  slot_start: string;
  slot_end: string;
  status: "AVAILABLE" | "FULL" | "CUTOFF";
  remaining_hint?: number | null;
};

type SlotDay = {
  date: string;
  slots: SlotOption[];
};

type HoldResponse = {
  id: string;
  zone_id: string;
  slot_start: string;
  slot_end: string;
  expires_at: string;
  price_breakdown: {
    subtotal_paise: number;
    travel_charge_paise: number;
    cgst_paise: number;
    sgst_paise: number;
    total_paise: number;
  };
};

function formatTimeIST(iso: string): string {
  return new Date(iso).toLocaleTimeString("en-IN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: true,
    timeZone: "Asia/Kolkata",
  });
}

function isoDateOffset(days: number): string {
  const d = new Date(Date.now() + days * 86400000);
  return d.toISOString().slice(0, 10);
}

export function BookingFlow({
  services,
  initialServiceId,
}: {
  services: ServiceItem[];
  initialServiceId?: string;
}) {
  const router = useRouter();
  const [serviceId, setServiceId] = useState<string>(initialServiceId ?? services[0]?.id ?? "");
  const [vehicles, setVehicles] = useState<VehicleItem[] | null>(null);
  const [addresses, setAddresses] = useState<AddressItem[] | null>(null);
  const [vehicleId, setVehicleId] = useState<string>("");
  const [addressId, setAddressId] = useState<string>("");

  const [zoneId, setZoneId] = useState<string | null>(null);
  const [zoneName, setZoneName] = useState<string | null>(null);
  const [serviceable, setServiceable] = useState<boolean | null>(null);

  const [days, setDays] = useState<SlotDay[]>([]);
  const [selectedDay, setSelectedDay] = useState<string>("");
  const [selectedSlot, setSelectedSlot] = useState<SlotOption | null>(null);
  const [loadingSlots, setLoadingSlots] = useState(false);

  const [hold, setHold] = useState<HoldResponse | null>(null);
  const [problemDesc, setProblemDesc] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Load customer's saved vehicles and addresses.
  useEffect(() => {
    let cancelled = false;
    async function load() {
      try {
        const [vRes, aRes] = await Promise.all([
          fetch("/api/v1/me/vehicles", { cache: "no-store" }),
          fetch("/api/v1/me/addresses", { cache: "no-store" }),
        ]);
        if (!vRes.ok || !aRes.ok) {
          throw new Error("Could not load your vehicles and addresses.");
        }
        const vJson = await vRes.json();
        const aJson = await aRes.json();
        if (cancelled) return;
        const vItems: VehicleItem[] = vJson.items ?? [];
        const aItems: AddressItem[] = aJson.items ?? [];
        setVehicles(vItems);
        setAddresses(aItems);
        if (vItems[0]) setVehicleId(vItems[0].id);
        if (aItems[0]) setAddressId(aItems[0].id);
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load account data.");
      }
    }
    load();
    return () => {
      cancelled = true;
    };
  }, []);

  const selectedAddress = useMemo(
    () => addresses?.find((a) => a.id === addressId) ?? null,
    [addresses, addressId],
  );

  // Check serviceability & load slots whenever address changes.
  useEffect(() => {
    if (!selectedAddress) return;
    let cancelled = false;
    setLoadingSlots(true);
    setError(null);
    setHold(null);
    setSelectedSlot(null);

    async function checkAndLoad() {
      try {
        const checkRes = await fetch("/api/v1/public/serviceability/check", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            location: selectedAddress!.location,
            pincode: selectedAddress!.pincode,
          }),
        });
        const checkJson = await checkRes.json();
        if (cancelled) return;
        if (!checkRes.ok || !checkJson.serviceable || !checkJson.zone?.id) {
          setServiceable(false);
          setZoneId(null);
          setZoneName(null);
          setDays([]);
          setLoadingSlots(false);
          return;
        }
        setServiceable(true);
        setZoneId(checkJson.zone.id);
        setZoneName(checkJson.zone.name);

        const from = isoDateOffset(1);
        const to = isoDateOffset(7);
        const slotsRes = await fetch(
          `/api/v1/public/slots?zone_id=${encodeURIComponent(checkJson.zone.id)}&from_date=${from}&to_date=${to}`,
          { cache: "no-store" },
        );
        const slotsJson = await slotsRes.json();
        if (cancelled) return;
        const dList: SlotDay[] = slotsJson.days ?? [];
        setDays(dList);
        setSelectedDay(dList[0]?.date ?? "");
      } catch {
        if (!cancelled) setError("Could not check serviceability or load slots.");
      } finally {
        if (!cancelled) setLoadingSlots(false);
      }
    }
    checkAndLoad();
    return () => {
      cancelled = true;
    };
  }, [selectedAddress]);

  const activeDaySlots = useMemo(
    () => days.find((d) => d.date === selectedDay)?.slots ?? [],
    [days, selectedDay],
  );

  async function handleHold() {
    if (!vehicleId || !addressId || !zoneId || !serviceId || !selectedSlot) return;
    setBusy(true);
    setError(null);
    try {
      const res = await fetch("/api/v1/me/booking-holds", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": crypto.randomUUID(),
        },
        body: JSON.stringify({
          vehicle_id: vehicleId,
          address_id: addressId,
          zone_id: zoneId,
          service_ids: [serviceId],
          slot_start: selectedSlot.slot_start,
          slot_end: selectedSlot.slot_end,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setError(data.detail ?? "Could not reserve this slot.");
        return;
      }
      setHold(data);
    } catch {
      setError("Network error while reserving slot.");
    } finally {
      setBusy(false);
    }
  }

  async function handleConfirm() {
    if (!hold) return;
    setBusy(true);
    setError(null);
    try {
      const res = await fetch("/api/v1/me/bookings", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": crypto.randomUUID(),
        },
        body: JSON.stringify({
          hold_id: hold.id,
          problem_description: problemDesc.trim() || undefined,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setError(data.detail ?? "Could not confirm booking.");
        return;
      }
      router.push("/account/bookings");
      router.refresh();
    } catch {
      setError("Network error while confirming booking.");
    } finally {
      setBusy(false);
    }
  }

  if (vehicles === null || addresses === null) {
    return (
      <div className="flex flex-col gap-4 pt-6">
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-8">
      {error ? <Notice tone="critical">{error}</Notice> : null}

      {/* Step 1: Service, Vehicle, Address */}
      <section className="grid gap-6 rounded-s border border-line bg-surface p-6 md:grid-cols-3">
        <label className="flex flex-col gap-2">
          <span className="type-label text-fg-tertiary">01 · Service</span>
          <select
            value={serviceId}
            onChange={(e) => {
              setServiceId(e.target.value);
              setHold(null);
            }}
            className="h-control-m rounded-xs border border-line-strong bg-canvas px-3 type-body text-fg focus-visible:focus-ring"
          >
            {services.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
                {s.starting_price_paise != null ? ` (${formatPaise(s.starting_price_paise)})` : ""}
              </option>
            ))}
          </select>
        </label>

        <div className="flex flex-col gap-2">
          <span className="type-label text-fg-tertiary">02 · Vehicle</span>
          {vehicles.length === 0 ? (
            <Link href="/account/vehicles" className="type-body-s font-semibold text-fg-accent underline underline-offset-4">
              Add a vehicle first →
            </Link>
          ) : (
            <select
              value={vehicleId}
              onChange={(e) => {
                setVehicleId(e.target.value);
                setHold(null);
              }}
              className="h-control-m rounded-xs border border-line-strong bg-canvas px-3 type-body text-fg focus-visible:focus-ring"
            >
              {vehicles.map((v) => (
                <option key={v.id} value={v.id}>
                  {v.registration_number}
                  {v.nickname ? ` · ${v.nickname}` : ""}
                </option>
              ))}
            </select>
          )}
        </div>

        <div className="flex flex-col gap-2">
          <span className="type-label text-fg-tertiary">03 · Service address</span>
          {addresses.length === 0 ? (
            <Link href="/account/addresses" className="type-body-s font-semibold text-fg-accent underline underline-offset-4">
              Add an address first →
            </Link>
          ) : (
            <select
              value={addressId}
              onChange={(e) => setAddressId(e.target.value)}
              className="h-control-m rounded-xs border border-line-strong bg-canvas px-3 type-body text-fg focus-visible:focus-ring"
            >
              {addresses.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.label} · {a.pincode}
                </option>
              ))}
            </select>
          )}
        </div>
      </section>

      {/* Step 2: Serviceability & IST Slots */}
      {serviceable === false ? (
        <Notice tone="critical">
          This address is outside our South Bangalore launch zone. Choose a South Bangalore address to book.
        </Notice>
      ) : null}

      {serviceable && zoneName ? (
        <section className="flex flex-col gap-5 rounded-s border border-line bg-surface p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p className="type-label text-fg-tertiary">04 · Choose arrival window (IST)</p>
              <p className="type-body-s text-fg-secondary">Zone: {zoneName}</p>
            </div>
            <StatusChip tone="success">Serviceable</StatusChip>
          </div>

          {loadingSlots ? (
            <Skeleton className="h-24 w-full" />
          ) : (
            <>
              <div className="flex flex-wrap gap-2">
                {days.map((d) => (
                  <button
                    key={d.date}
                    type="button"
                    onClick={() => {
                      setSelectedDay(d.date);
                      setSelectedSlot(null);
                      setHold(null);
                    }}
                    className={`h-control-m cursor-pointer rounded-xs border px-3 type-readout-s transition-colors focus-visible:focus-ring ${
                      selectedDay === d.date
                        ? "border-accent-edge bg-accent text-fg-on-accent font-semibold"
                        : "border-line bg-canvas text-fg hover:border-line-emphasis"
                    }`}
                  >
                    {d.date}
                  </button>
                ))}
              </div>

              <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
                {activeDaySlots.map((slot) => {
                  const isSelected = selectedSlot?.slot_start === slot.slot_start;
                  const disabled = slot.status !== "AVAILABLE";
                  return (
                    <button
                      key={slot.slot_start}
                      type="button"
                      disabled={disabled}
                      onClick={() => {
                        setSelectedSlot(slot);
                        setHold(null);
                      }}
                      className={`flex flex-col items-start gap-1 rounded-xs border p-3 text-left transition-colors focus-visible:focus-ring ${
                        disabled
                          ? "cursor-not-allowed border-line bg-surface-sunken text-fg-disabled"
                          : isSelected
                            ? "border-accent-edge bg-surface-accent text-fg"
                            : "cursor-pointer border-line-strong bg-canvas text-fg hover:border-accent"
                      }`}
                    >
                      <span className="type-readout-s font-semibold">{formatTimeIST(slot.slot_start)}</span>
                      <span className="type-caption text-fg-tertiary">
                        {slot.status === "AVAILABLE"
                          ? `${slot.remaining_hint ?? 1} open`
                          : slot.status === "FULL"
                            ? "Full"
                            : "Closed"}
                      </span>
                    </button>
                  );
                })}
              </div>

              {selectedSlot && !hold ? (
                <div className="pt-2">
                  <Button size="l" disabled={busy || !vehicleId} onClick={handleHold}>
                    {busy ? "Reserving slot…" : "Reserve slot for 10 min"}
                  </Button>
                </div>
              ) : null}
            </>
          )}
        </section>
      ) : null}

      {/* Step 3: Hold summary & Confirm */}
      {hold ? (
        <section className="flex flex-col gap-5 rounded-s border border-accent-edge bg-surface p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="type-title-m">Slot reserved — review &amp; confirm</h2>
            <StatusChip tone="attention">Held 10 min</StatusChip>
          </div>
          <dl className="grid gap-2 border-y border-line py-4 type-body-s">
            <div className="flex justify-between">
              <dt className="text-fg-secondary">Service subtotal</dt>
              <dd className="numeric font-semibold">{formatPaise(hold.price_breakdown.subtotal_paise)}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-fg-secondary">Travel charge</dt>
              <dd className="numeric">{formatPaise(hold.price_breakdown.travel_charge_paise)}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-fg-secondary">GST (CGST 9% + SGST 9%)</dt>
              <dd className="numeric">
                {formatPaise(hold.price_breakdown.cgst_paise + hold.price_breakdown.sgst_paise)}
              </dd>
            </div>
            <div className="flex justify-between border-t border-line pt-2 type-title-s">
              <dt>Estimated total</dt>
              <dd className="numeric">{formatPaise(hold.price_breakdown.total_paise)}</dd>
            </div>
          </dl>

          <label className="flex flex-col gap-2">
            <span className="type-label text-fg-tertiary">Notes for the mechanic (optional)</span>
            <textarea
              rows={2}
              value={problemDesc}
              onChange={(e) => setProblemDesc(e.target.value)}
              placeholder="e.g. Slight squeak from front brakes, basement parking B2"
              className="rounded-xs border border-line-strong bg-canvas p-3 type-body text-fg focus-visible:focus-ring"
            />
          </label>

          <div className="flex flex-wrap items-center gap-4">
            <Button size="l" disabled={busy} onClick={handleConfirm}>
              {busy ? "Confirming…" : "Confirm booking"}
            </Button>
          </div>
        </section>
      ) : null}
    </div>
  );
}
