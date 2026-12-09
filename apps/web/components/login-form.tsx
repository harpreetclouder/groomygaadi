"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { Button, Notice, OtpInput, TextField } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { displayPhone, normalisePhone } from "@/lib/phone";
import { asProblem, describeProblem } from "@/lib/problem";

const NETWORK_ERROR = "We couldn't reach the server. Check your connection and try again.";

/**
 * Two steps: mobile number, then the 6-digit code. The number is kept in component state only,
 * so it never appears in the URL, history or logs. The API answers the same way for known and
 * unknown numbers, so this screen cannot reveal which numbers have accounts.
 */
export function LoginForm({ next }: { next: string }) {
  const router = useRouter();
  const [step, setStep] = useState<"phone" | "code">("phone");
  const [phoneInput, setPhoneInput] = useState("");
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [phoneError, setPhoneError] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState<"request" | "verify" | null>(null);
  const [cooldown, setCooldown] = useState(0);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = window.setTimeout(() => setCooldown((s) => s - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [cooldown]);

  async function requestCode(e164: string) {
    setError(null);
    setBusy("request");
    try {
      const { data, response, error: err } = await browserApi.POST("/v1/auth/otp/request", {
        body: { phone_e164: e164, audience: "CUSTOMER" },
      });
      if (!response.ok) {
        setError(describeProblem(asProblem(err)));
        return;
      }
      setPhone(e164);
      setCode("");
      setStep("code");
      setCooldown(data?.resend_after_seconds ?? 30);
    } catch {
      setError(NETWORK_ERROR);
    } finally {
      setBusy(null);
    }
  }

  function onPhoneSubmit(e: FormEvent) {
    e.preventDefault();
    const e164 = normalisePhone(phoneInput);
    if (!e164) {
      setPhoneError("Enter a valid 10-digit mobile number.");
      return;
    }
    setPhoneError(null);
    void requestCode(e164);
  }

  async function verify(digits: string) {
    if (digits.length !== 6 || busy) return;
    setError(null);
    setBusy("verify");
    try {
      const { response, error: err } = await browserApi.POST("/v1/auth/otp/verify", {
        body: { phone_e164: phone, audience: "CUSTOMER", code: digits, device_label: "Web browser" },
      });
      if (response.ok) {
        router.replace(next);
        router.refresh();
        return;
      }
      const problem = asProblem(err);
      setError(describeProblem(problem));
      if (problem.code !== "RATE_LIMITED") setCode("");
    } catch {
      setError(NETWORK_ERROR);
    } finally {
      setBusy(null);
    }
  }

  if (step === "phone") {
    return (
      <form onSubmit={onPhoneSubmit} noValidate className="flex flex-col gap-6">
        <TextField
          label="Mobile number (India, +91)"
          inputMode="tel"
          autoComplete="tel-national"
          placeholder="98450 12345"
          value={phoneInput}
          onChange={(e) => setPhoneInput(e.target.value)}
          hint="We'll text you a 6-digit code. No password needed."
          error={phoneError ?? undefined}
        />
        {error ? <Notice tone="critical">{error}</Notice> : null}
        <Button type="submit" size="l" fullWidth loading={busy === "request"}>
          Send code
        </Button>
        <LocalTestNote />
      </form>
    );
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        void verify(code);
      }}
      noValidate
      className="flex flex-col gap-6"
    >
      <p className="type-body text-fg-secondary">
        Enter the 6-digit code we sent by SMS to <span className="numeric font-semibold text-fg">{displayPhone(phone)}</span>.
      </p>
      <OtpInput
        label="One-time code"
        value={code}
        onChange={setCode}
        onComplete={(digits) => void verify(digits)}
        error={error ?? undefined}
        autoFocus
      />
      <Button type="submit" size="l" fullWidth loading={busy === "verify"} disabled={code.length !== 6}>
        Verify and sign in
      </Button>
      <div className="flex flex-wrap items-center gap-3">
        <Button
          type="button"
          variant="secondary"
          size="m"
          disabled={cooldown > 0 || busy !== null}
          onClick={() => void requestCode(phone)}
        >
          {cooldown > 0 ? `Resend code in ${cooldown}s` : "Resend code"}
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="m"
          onClick={() => {
            setStep("phone");
            setCode("");
            setError(null);
          }}
        >
          Change number
        </Button>
      </div>
      <LocalTestNote />
    </form>
  );
}

/** Non-production builds store codes in the sandbox outbox instead of sending SMS. */
function LocalTestNote() {
  if (process.env.NODE_ENV === "production") return null;
  return (
    <Notice tone="info">
      Local test mode: codes go to the sandbox outbox, not SMS. Read them from GET /v1/test/sandbox-outbox.
    </Notice>
  );
}
