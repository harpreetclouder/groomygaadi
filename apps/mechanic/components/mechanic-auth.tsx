"use client";

import { useState } from "react";
import { checkIndianMobile, checkOtp, indianMobileE164 } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "/api";

export function MechanicAuth({ onSignedIn }: { onSignedIn: () => void }) {
  const [phone, setPhone] = useState("+91");
  const [code, setCode] = useState("");
  const [step, setStep] = useState<"phone" | "code">("phone");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function requestOtp(e: React.FormEvent) {
    e.preventDefault();
    const phoneMessage = checkIndianMobile(phone);
    if (phoneMessage) {
      setError(phoneMessage);
      return;
    }
    const e164 = indianMobileE164(phone);
    if (!e164) return;
    setBusy(true);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/otp/request`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone_e164: e164, audience: "MECHANIC" }),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) throw new Error(body?.detail ?? `OTP request failed (${res.status})`);
      setStep("code");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to send OTP.");
    } finally {
      setBusy(false);
    }
  }

  async function verifyOtp(e: React.FormEvent) {
    e.preventDefault();
    const codeMessage = checkOtp(code);
    if (codeMessage) {
      setError(codeMessage);
      return;
    }
    const e164 = indianMobileE164(phone);
    if (!e164) {
      setError(checkIndianMobile(phone) ?? "Enter a valid 10-digit mobile number.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/otp/verify`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone_e164: e164, code: code.trim(), audience: "MECHANIC" }),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) throw new Error(body?.detail ?? `OTP verify failed (${res.status})`);
      onSignedIn();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to verify OTP.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="mt-4 rounded-sm border-2 border-line-strong bg-canvas p-4">
      <p className="type-body font-semibold text-fg">Mechanic Sign In</p>
      {error && (
        <p id="mechanic-auth-error" role="alert" className="mt-2 type-body-s font-semibold text-danger">
          {error}
        </p>
      )}
      {step === "code" ? (
        <p className="mt-2 type-body-s text-fg-secondary">Enter 12345 to sign in. Paid SMS is not connected yet.</p>
      ) : null}
      {step === "phone" ? (
        <form onSubmit={(e) => void requestOtp(e)} className="mt-3 flex flex-col gap-3 sm:flex-row">
          <input
            type="tel"
            value={phone}
            onChange={(e) => {
              const next = e.target.value;
              setPhone(next);
              setError((current) => (current ? (checkIndianMobile(next) ?? null) : current));
            }}
            onBlur={(e) => setError(checkIndianMobile(e.currentTarget.value) ?? null)}
            placeholder="98450 12345"
            autoComplete="tel"
            inputMode="tel"
            aria-label="Mechanic phone number"
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? "mechanic-auth-error" : undefined}
            className="min-h-[48px] flex-1 rounded-sm border-2 border-line-strong bg-surface px-3 font-mono text-base text-fg"
            required
          />
          <button
            type="submit"
            disabled={busy}
            className="inline-flex min-h-[48px] items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-5 py-3 type-label font-semibold text-fg-on-accent"
          >
            {busy ? "Sending..." : "Send OTP"}
          </button>
        </form>
      ) : (
        <form onSubmit={(e) => void verifyOtp(e)} className="mt-3 flex flex-col gap-3 sm:flex-row">
          <input
            type="text"
            inputMode="numeric"
            value={code}
            onChange={(e) => {
              const next = e.target.value.replace(/\D/g, "").slice(0, 6);
              setCode(next);
              setError((current) => (current ? (checkOtp(next) ?? null) : current));
            }}
            onBlur={(e) => setError(checkOtp(e.currentTarget.value) ?? null)}
            placeholder="12345"
            autoComplete="one-time-code"
            aria-label="OTP code"
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? "mechanic-auth-error" : undefined}
            className="min-h-[48px] flex-1 rounded-sm border-2 border-line-strong bg-surface px-3 font-mono text-base text-fg"
            required
          />
          <button
            type="submit"
            disabled={busy}
            className="inline-flex min-h-[48px] items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-5 py-3 type-label font-semibold text-fg-on-accent"
          >
            {busy ? "Verifying..." : "Sign In"}
          </button>
        </form>
      )}
    </div>
  );
}
