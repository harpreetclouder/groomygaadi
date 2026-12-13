"use client";

import Image from "next/image";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  Button,
  Notice,
  Skeleton,
  StatusChip,
  TextAreaField,
  TextField,
  checkCoupon,
  checkOptionalMax,
  fieldSelectClass,
} from "@groomygaadi/ui";
import { formatPaise } from "@/lib/money";
import { VISIT_STEPS } from "@/lib/visit-story";
import {
  SlotCalendar,
  SlotDay,
  SlotOption,
  daysInMonth,
  firstBookableDate,
  formatTimeIST,
  loadSlotDays,
  ymd,
} from "./slot-calendar";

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

type HoldResponse = {
  id: string;
  zone_id: string;
  slot_start: string;
  slot_end: string;
  expires_at: string;
  price_breakdown: {
    subtotal_paise: number;
    travel_charge_paise: number;
    discount_paise?: number;
    cgst_paise: number;
    sgst_paise: number;
    total_paise: number;
  };
};

type ConfirmedBooking = {
  id: string;
  ref: string;
  slot_start: string;
  slot_end: string;
  price_breakdown: { total_paise: number };
};;

export function BookingFlow({
  services,
  initialServiceId,
}: {
  services: ServiceItem[];
  initialServiceId?: string;
}) {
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
  const firstOpen = firstBookableDate();
  const [calendarYear, setCalendarYear] = useState(() => Number(firstOpen.slice(0, 4)));
  const [calendarMonth, setCalendarMonth] = useState(() => Number(firstOpen.slice(5, 7)));

  const [hold, setHold] = useState<HoldResponse | null>(null);
  const [confirmed, setConfirmed] = useState<ConfirmedBooking | null>(null);
  const [copied, setCopied] = useState(false);
  const [problemDesc, setProblemDesc] = useState("");
  const [couponCode, setCouponCode] = useState("");
  const [couponError, setCouponError] = useState<string | undefined>();
  const [notesError, setNotesError] = useState<string | undefined>();
  const [couponNote, setCouponNote] = useState<string | null>(null);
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

        const monthStart = ymd(calendarYear, calendarMonth, 1);
        const monthEnd = ymd(calendarYear, calendarMonth, daysInMonth(calendarYear, calendarMonth));
        const from = monthStart < firstBookableDate() ? firstBookableDate() : monthStart;
        const dList = from > monthEnd ? [] : await loadSlotDays(checkJson.zone.id, from, monthEnd);
        if (cancelled) return;
        setDays(dList);
        const firstOpenDay = dList.find((d) => (d.slots ?? []).some((slot) => slot.status === "AVAILABLE"))?.date
          ?? dList[0]?.date
          ?? "";
        setSelectedDay((current) => (dList.some((d) => d.date === current) ? current : firstOpenDay));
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
  }, [selectedAddress, calendarYear, calendarMonth]);

  function shiftMonth(delta: number) {
    const next = new Date(Date.UTC(calendarYear, calendarMonth - 1 + delta, 1));
    setCalendarYear(next.getUTCFullYear());
    setCalendarMonth(next.getUTCMonth() + 1);
    setSelectedSlot(null);
    setHold(null);
  }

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
    const couponMessage = checkCoupon(couponCode);
    const notesMessage = checkOptionalMax(problemDesc, 1000, "Keep notes within 1000 characters.");
    setCouponError(couponMessage);
    setNotesError(notesMessage);
    if (couponMessage || notesMessage) return;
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
          coupon_code: couponCode.trim() || undefined,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setError(data.detail ?? "Could not confirm booking.");
        return;
      }
      setConfirmed({
        id: data.id,
        ref: data.ref,
        slot_start: data.slot_start,
        slot_end: data.slot_end,
        price_breakdown: { total_paise: data.price_breakdown?.total_paise ?? hold.price_breakdown.total_paise },
      });
      setHold(null);
      setCouponCode("");
      setCouponNote(null);
    } catch {
      setError("Network error while confirming booking.");
    } finally {
      setBusy(false);
    }
  }

  async function copyRef() {
    if (!confirmed) return;
    try {
      await navigator.clipboard.writeText(confirmed.ref);
      setCopied(true);
    } catch {
      setCopied(false);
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

  if (confirmed) {
    const date = new Date(confirmed.slot_start).toLocaleDateString("en-IN", {
      weekday: "short",
      day: "numeric",
      month: "short",
      timeZone: "Asia/Kolkata",
    });
    return (
      <section className="flex flex-col gap-6 rounded-s border border-line bg-surface p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="type-label text-fg-accent">Doorstep booking · South Bangalore</p>
          <StatusChip tone="success">Booking confirmed</StatusChip>
        </div>
        <div className="flex flex-wrap items-end justify-between gap-3">
          <h2 className="type-readout-l numeric">{confirmed.ref}</h2>
          <button
            type="button"
            onClick={() => void copyRef()}
            className="type-body-s font-semibold text-fg-accent underline underline-offset-4 focus-visible:focus-ring"
          >
            {copied ? "Copied" : "Copy reference"}
          </button>
        </div>
        <p className="type-readout-m text-fg">
          {date} · {formatTimeIST(confirmed.slot_start)} – {formatTimeIST(confirmed.slot_end)} IST
        </p>
        <p className="type-body-s text-fg-secondary">
          A mechanic is being assigned. Tracking starts after check-in. You will get the confirmation in your account.
        </p>
        <div className="flex justify-between border-y border-line py-4 type-title-s">
          <span>Estimated total</span>
          <span className="numeric">{formatPaise(confirmed.price_breakdown.total_paise)}</span>
        </div>
        <div>
          <p className="type-label text-fg-tertiary">What happens next</p>
          <ol className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {VISIT_STEPS.map((step) => (
              <li key={step.id} className="overflow-hidden rounded-xs border border-line bg-canvas">
                <div className="relative aspect-[4/5] bg-surface-sunken">
                  <Image
                    src={step.src}
                    alt={step.alt}
                    fill
                    sizes="(min-width: 1024px) 18rem, (min-width: 640px) 40vw, 100vw"
                    className={step.kind === "screen" ? "object-contain object-top" : "object-cover object-[center_28%]"}
                  />
                </div>
                <div className="p-3">
                  <p className="type-readout-s text-fg-accent">{step.kicker}</p>
                  <p className="type-title-s mt-1">{step.title}</p>
                </div>
              </li>
            ))}
          </ol>
        </div>
        <div className="flex flex-wrap items-center gap-4">
          <Link
            href="/account/bookings"
            className="inline-flex h-control-l items-center rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent hover:bg-accent-hover focus-visible:focus-ring"
          >
            View my bookings
          </Link>
        </div>
      </section>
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
            className={fieldSelectClass}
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
              className={fieldSelectClass}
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
              className={fieldSelectClass}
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
        <section className="flex min-w-0 flex-col gap-5 rounded-s border border-line bg-surface p-4 md:p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p className="type-label text-fg-tertiary">04 · Choose arrival window (IST)</p>
              <p className="type-body-s text-fg-secondary">
                Zone: {zoneName} · 10:00 AM–9:00 PM · 90-minute windows from 5 January 2027
              </p>
            </div>
            <StatusChip tone="success">Serviceable</StatusChip>
          </div>

          {loadingSlots ? (
            <Skeleton className="h-24 w-full" />
          ) : (
            <>
              <SlotCalendar
                days={days}
                selectedDay={selectedDay}
                selectedSlot={selectedSlot}
                calendarYear={calendarYear}
                calendarMonth={calendarMonth}
                onShiftMonth={shiftMonth}
                onSelectDay={(date) => {
                  setSelectedDay(date);
                  setSelectedSlot(null);
                  setHold(null);
                }}
                onSelectSlot={(slot) => {
                  setSelectedSlot(slot);
                  setHold(null);
                }}
              />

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
            {(hold.price_breakdown.discount_paise ?? 0) > 0 ? (
              <div className="flex justify-between">
                <dt className="text-fg-secondary">Launch coupon</dt>
                <dd className="numeric">−{formatPaise(hold.price_breakdown.discount_paise ?? 0)}</dd>
              </div>
            ) : null}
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

          <div className="flex flex-col gap-3">
            <TextField
              label="Launch coupon"
              value={couponCode}
              onChange={(e) => {
                setCouponCode(e.target.value.toUpperCase());
                setCouponError(undefined);
              }}
              check={checkCoupon}
              error={couponError}
              optional
              spellCheck={false}
              autoCapitalize="characters"
              maxLength={12}
              hint="Enter the ₹200 code from the launch form."
            />
            <Button
              type="button"
              variant="secondary"
              disabled={busy || !couponCode.trim()}
              onClick={async () => {
                if (!hold) return;
                const couponMessage = checkCoupon(couponCode);
                if (couponMessage) {
                  setCouponError(couponMessage);
                  return;
                }
                setBusy(true);
                setError(null);
                try {
                  const res = await fetch(`/api/v1/me/booking-holds/${hold.id}/coupon-preview`, {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ coupon_code: couponCode.trim() }),
                  });
                  const data = await res.json();
                  if (!res.ok) {
                    setError(data.detail ?? "Could not apply that coupon.");
                    return;
                  }
                  setHold({ ...hold, price_breakdown: data.price_breakdown });
                  setCouponNote("Coupon applied to this estimate. It is redeemed when you confirm.");
                } catch {
                  setError("Network error while checking the coupon.");
                } finally {
                  setBusy(false);
                }
              }}
            >
              Apply coupon
            </Button>
            {couponNote ? <p className="type-body-s text-fg-secondary">{couponNote}</p> : null}
          </div>

          <TextAreaField
            label="Notes for the mechanic"
            optional
            rows={2}
            maxLength={1000}
            value={problemDesc}
            onChange={(e) => {
              setProblemDesc(e.target.value);
              setNotesError(undefined);
            }}
            check={(value) => checkOptionalMax(value, 1000, "Keep notes within 1000 characters.")}
            error={notesError}
            placeholder="e.g. Slight squeak from front brakes, basement parking B2"
          />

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
