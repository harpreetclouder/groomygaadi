"use client";

import { useState } from "react";
import { Button } from "@groomygaadi/ui";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export function StaffAuth({ onSignedIn }: { onSignedIn?: () => void }) {
  const [phone, setPhone] = useState("+91");
  const [code, setCode] = useState("");
  const [step, setStep] = useState<"phone" | "code">("phone");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  async function requestOtp(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/otp/request`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone_e164: phone.trim(), audience: "STAFF" }),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) throw new Error(body?.detail ?? `OTP request failed (${res.status})`);
      setStep("code");
      setNotice("OTP sent (check sandbox outbox in dev).");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to request OTP.");
    } finally {
      setBusy(false);
    }
  }

  async function verifyOtp(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/v1/auth/otp/verify`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ phone_e164: phone.trim(), code: code.trim(), audience: "STAFF" }),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) throw new Error(body?.detail ?? `OTP verify failed (${res.status})`);
      setNotice("Signed in as STAFF.");
      setStep("phone");
      setCode("");
      onSignedIn?.();
      window.location.reload();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to verify OTP.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="rounded-sm border border-line bg-surface p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <p className="type-label text-fg-accent">Staff Session</p>
          <p className="type-body-s text-fg-secondary">Sign in with your STAFF phone number to manage live operations.</p>
        </div>
        {step === "phone" ? (
          <form onSubmit={(e) => void requestOtp(e)} className="flex flex-wrap items-center gap-2">
            <input
              type="tel"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder="+919800000001"
              aria-label="Staff phone number"
              className="w-44 rounded-sm border border-line bg-surface-sunken px-3 py-1.5 font-mono text-xs text-fg"
              required
            />
            <Button type="submit" variant="primary" disabled={busy}>
              {busy ? "Sending..." : "Send OTP"}
            </Button>
          </form>
        ) : (
          <form onSubmit={(e) => void verifyOtp(e)} className="flex flex-wrap items-center gap-2">
            <input
              type="text"
              inputMode="numeric"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="6-digit OTP"
              aria-label="OTP code"
              className="w-32 rounded-sm border border-line bg-surface-sunken px-3 py-1.5 font-mono text-xs text-fg"
              required
            />
            <Button type="submit" variant="primary" disabled={busy}>
              {busy ? "Verifying..." : "Verify"}
            </Button>
            <Button type="button" variant="secondary" onClick={() => setStep("phone")}>
              Back
            </Button>
          </form>
        )}
      </div>
      {notice && <p className="mt-2 type-body-s text-fg-secondary">{notice}</p>}
      {error && <p role="alert" className="mt-2 type-body-s text-danger">{error}</p>}
    </section>
  );
}
