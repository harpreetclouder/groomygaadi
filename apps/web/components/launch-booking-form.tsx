"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import {
  Button,
  Notice,
  SelectField,
  Skeleton,
  TextField,
  checkEmail,
  checkIndianMobile,
  checkName,
  checkPincode,
  fieldErrors,
  focusFirstInvalid,
  indianMobileE164,
} from "@groomygaadi/ui";
import {
  LAUNCH_ZONE_ID,
  SlotCalendar,
  SlotDay,
  SlotOption,
  daysInMonth,
  firstBookableDate,
  formatTimeIST,
  loadSlotDays,
  ymd,
} from "./slot-calendar";

export type LaunchServiceOption = { id: string; name: string };

export function LaunchBookingForm({ services }: { services: LaunchServiceOption[] }) {
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [pincode, setPincode] = useState("");
  const [serviceId, setServiceId] = useState(services[0]?.id ?? "");
  const [consent, setConsent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<{ name?: string; email?: string; phone?: string; pincode?: string; consent?: string }>({});
  const [days, setDays] = useState<SlotDay[]>([]);
  const [loadingSlots, setLoadingSlots] = useState(true);
  const firstOpen = firstBookableDate();
  const [calendarYear, setCalendarYear] = useState(() => Number(firstOpen.slice(0, 4)));
  const [calendarMonth, setCalendarMonth] = useState(() => Number(firstOpen.slice(5, 7)));
  const [selectedDay, setSelectedDay] = useState("");
  const [selectedSlot, setSelectedSlot] = useState<SlotOption | null>(null);
  const [booked, setBooked] = useState<{
    code: string;
    emailSent: boolean;
    slotStart: string;
    slotEnd: string;
  } | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoadingSlots(true);
    const monthStart = ymd(calendarYear, calendarMonth, 1);
    const monthEnd = ymd(calendarYear, calendarMonth, daysInMonth(calendarYear, calendarMonth));
    const from = monthStart < firstBookableDate() ? firstBookableDate() : monthStart;
    async function load() {
      try {
        const dList = from > monthEnd ? [] : await loadSlotDays(LAUNCH_ZONE_ID, from, monthEnd);
        if (cancelled) return;
        setDays(dList);
        const firstOpenDay =
          dList.find((d) => (d.slots ?? []).some((slot) => slot.status === "AVAILABLE"))?.date ?? dList[0]?.date ?? "";
        setSelectedDay((current) => (dList.some((d) => d.date === current) ? current : firstOpenDay));
        setSelectedSlot(null);
      } catch {
        if (!cancelled) setError("Could not load arrival windows.");
      } finally {
        if (!cancelled) setLoadingSlots(false);
      }
    }
    void load();
    return () => {
      cancelled = true;
    };
  }, [calendarYear, calendarMonth]);

  const selectedLabel = useMemo(() => {
    if (!selectedSlot) return null;
    const date = new Date(selectedSlot.slot_start).toLocaleDateString("en-IN", {
      weekday: "short",
      day: "numeric",
      month: "short",
      timeZone: "Asia/Kolkata",
    });
    return `${date} · ${formatTimeIST(selectedSlot.slot_start)} – ${formatTimeIST(selectedSlot.slot_end)} IST`;
  }, [selectedSlot]);

  function shiftMonth(delta: number) {
    const next = new Date(Date.UTC(calendarYear, calendarMonth - 1 + delta, 1));
    setCalendarYear(next.getUTCFullYear());
    setCalendarMonth(next.getUTCMonth() + 1);
    setSelectedSlot(null);
  }

  function clearField(key: "name" | "email" | "phone" | "pincode" | "consent") {
    setFields((prev) => (prev[key] ? { ...prev, [key]: undefined } : prev));
  }

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const next = fieldErrors({
      name: checkName(fullName),
      email: checkEmail(email),
      phone: checkIndianMobile(phone),
      pincode: checkPincode(pincode, false),
      consent: consent ? undefined : "Consent is required before we store this booking.",
    });
    setFields(next);
    const slotMessage = selectedSlot ? null : "Choose a date and an open arrival window.";
    setError(slotMessage);
    if (Object.keys(next).length > 0 || slotMessage) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    const e164 = indianMobileE164(phone);
    if (!e164 || !selectedSlot) return;
    setBusy(true);
    try {
      const res = await fetch("/api/v1/public/launch-bookings", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          full_name: fullName.trim(),
          email: email.trim(),
          phone_e164: e164,
          pincode: pincode.trim() || undefined,
          service_id: serviceId || undefined,
          zone_id: LAUNCH_ZONE_ID,
          slot_start: selectedSlot.slot_start,
          slot_end: selectedSlot.slot_end,
          consent_granted: true,
          consent_text_version: "v1",
        }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data.detail ?? "Could not save this booking.");
        return;
      }
      setBooked({
        code: data.coupon_code,
        emailSent: Boolean(data.email_sent),
        slotStart: data.slot_start ?? selectedSlot.slot_start,
        slotEnd: data.slot_end ?? selectedSlot.slot_end,
      });
    } catch {
      setError("Network error while saving the booking.");
    } finally {
      setBusy(false);
    }
  }

  if (booked) {
    const date = new Date(booked.slotStart).toLocaleDateString("en-IN", {
      weekday: "short",
      day: "numeric",
      month: "short",
      timeZone: "Asia/Kolkata",
    });
    return (
      <div className="flex flex-col gap-3 rounded-s border border-accent-edge bg-surface p-4 md:p-6">
        <p className="type-title-s">Booking confirmed</p>
        <p className="type-body text-fg">
          {date} · {formatTimeIST(booked.slotStart)} – {formatTimeIST(booked.slotEnd)} IST
        </p>
        <p className="type-body text-fg-secondary">
          Use <span className="font-semibold text-fg">{booked.code}</span> for flat ₹200 off when you confirm a booking
          with this mobile number.
        </p>
        <p className="type-body-s text-fg-secondary">
          {booked.emailSent
            ? "The booking details were sent to the launch inbox, and a confirmation was sent to your email."
            : "The booking is saved. Email delivery is not configured on this environment, so keep this page for the time and coupon."}
        </p>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} noValidate className="flex min-w-0 flex-col gap-4 rounded-s border border-line bg-surface p-4 md:p-6">
      <p className="type-body text-fg-secondary">
        Pick a date from 5 January 2027 and a 90-minute window, then fill in your details. Booked times stay hidden.
      </p>
      {error ? <Notice tone="critical">{error}</Notice> : null}
      <div className="flex flex-col gap-3">
        <p className="type-label text-fg-tertiary">Date and arrival window (IST)</p>
        {loadingSlots ? (
          <Skeleton className="h-40 w-full" />
        ) : (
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
            }}
            onSelectSlot={setSelectedSlot}
          />
        )}
        {selectedLabel ? <p className="type-body-s text-fg">{selectedLabel}</p> : null}
      </div>
      <TextField
        label="Full name"
        value={fullName}
        onChange={(e) => {
          setFullName(e.target.value);
          clearField("name");
        }}
        check={checkName}
        autoComplete="name"
        maxLength={120}
        error={fields.name}
        required
      />
      <TextField
        label="Email"
        type="email"
        inputMode="email"
        spellCheck={false}
        value={email}
        onChange={(e) => {
          setEmail(e.target.value);
          clearField("email");
        }}
        check={checkEmail}
        autoComplete="email"
        maxLength={254}
        error={fields.email}
        required
      />
      <TextField
        label="Mobile number"
        type="tel"
        inputMode="tel"
        value={phone}
        onChange={(e) => {
          setPhone(e.target.value);
          clearField("phone");
        }}
        check={checkIndianMobile}
        autoComplete="tel"
        placeholder="98450 12345"
        error={fields.phone}
        required
      />
      <TextField
        label="Pincode"
        value={pincode}
        onChange={(e) => {
          setPincode(e.target.value.replace(/\D/g, "").slice(0, 6));
          clearField("pincode");
        }}
        check={(value) => checkPincode(value, false)}
        optional
        inputMode="numeric"
        autoComplete="postal-code"
        maxLength={6}
        error={fields.pincode}
      />
      <SelectField label="Service" value={serviceId} onChange={(e) => setServiceId(e.target.value)} optional={services.length === 0}>
        <option value="">Choose later</option>
        {services.map((s) => (
          <option key={s.id} value={s.id}>
            {s.name}
          </option>
        ))}
      </SelectField>
      <label className="flex items-start gap-3 type-body-s text-fg-secondary">
        <input
          type="checkbox"
          className="mt-1"
          checked={consent}
          aria-invalid={fields.consent ? true : undefined}
          aria-describedby={fields.consent ? "launch-consent-error" : undefined}
          onChange={(e) => {
            setConsent(e.target.checked);
            clearField("consent");
          }}
        />
        <span>I agree to be contacted about this booking and to receive the confirmation by email.</span>
      </label>
      {fields.consent ? (
        <p id="launch-consent-error" className="type-body-s text-fg-critical">
          <span aria-hidden="true">✕ </span>
          {fields.consent}
        </p>
      ) : null}
      <Button type="submit" size="l" disabled={busy || loadingSlots}>
        {busy ? "Saving…" : "Book this window and get ₹200 off"}
      </Button>
    </form>
  );
}
