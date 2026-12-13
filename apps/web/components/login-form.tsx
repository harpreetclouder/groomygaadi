"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { Button, Notice, OtpInput, TextField, checkIndianMobile, focusFirstInvalid } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { displayPhone, normalisePhone } from "@/lib/phone";
import { asProblem, describeProblem } from "@/lib/problem";

const NETWORK_ERROR = "We couldn't reach the server. Check your connection and try again.";

/**
 * Google, Apple, or mobile number, then the sign-in code. The number is kept in component state only,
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
  const [oauthBusy, setOauthBusy] = useState<"google" | "apple" | null>(null);
  const [cooldown, setCooldown] = useState(0);

  function startProvider(provider: "google" | "apple") {
    setOauthBusy(provider);
    window.location.assign(`/api/v1/auth/oauth/${provider}/start?next=${encodeURIComponent(next)}`);
  }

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

  function onPhoneSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const message = checkIndianMobile(phoneInput);
    if (message) {
      setPhoneError(message);
      focusFirstInvalid(e.currentTarget);
      return;
    }
    const e164 = normalisePhone(phoneInput);
    if (!e164) return;
    setPhoneError(null);
    void requestCode(e164);
  }

  async function verify(digits: string) {
    if (digits.length !== 5 || busy) return;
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
      <div className="flex flex-col gap-6">
        <div className="flex flex-col gap-3">
          <Button
            type="button"
            variant="secondary"
            size="l"
            fullWidth
            icon={<GoogleMark />}
            loading={oauthBusy === "google"}
            disabled={oauthBusy !== null}
            onClick={() => startProvider("google")}
          >
            Continue with Google
          </Button>
          <Button
            type="button"
            variant="secondary"
            size="l"
            fullWidth
            icon={<AppleMark />}
            loading={oauthBusy === "apple"}
            disabled={oauthBusy !== null}
            onClick={() => startProvider("apple")}
          >
            Continue with Apple
          </Button>
        </div>
        <div className="flex items-center gap-3 text-fg-secondary">
          <span className="h-px flex-1 bg-line" />
          <span className="type-body-s">or</span>
          <span className="h-px flex-1 bg-line" />
        </div>
        <form onSubmit={onPhoneSubmit} noValidate className="flex flex-col gap-6">
          <TextField
            label="Mobile number (India, +91)"
            inputMode="tel"
            autoComplete="tel-national"
            placeholder="98450 12345"
            value={phoneInput}
            onChange={(e) => {
              setPhoneInput(e.target.value);
              if (phoneError) setPhoneError(null);
            }}
            check={checkIndianMobile}
            hint="Until SMS is connected, the sign-in code is 12345. No password needed."
            error={phoneError ?? undefined}
          />
          {error ? <Notice tone="critical">{error}</Notice> : null}
          <Button type="submit" size="l" fullWidth loading={busy === "request"} disabled={oauthBusy !== null}>
            Send code
          </Button>
        </form>
        <LocalTestNote />
      </div>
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
        Enter 12345 to sign in as <span className="numeric font-semibold text-fg">{displayPhone(phone)}</span>. SMS delivery starts after a paid provider is connected.
      </p>
      <OtpInput
        label="One-time code"
        value={code}
        onChange={setCode}
        onComplete={(digits) => void verify(digits)}
        error={error ?? undefined}
        autoFocus
        length={5}
      />
      <Button type="submit" size="l" fullWidth loading={busy === "verify"} disabled={code.length !== 5}>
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

/** Non-production builds use the static sign-in code until SMS is connected. */
function LocalTestNote() {
  if (process.env.NODE_ENV === "production") return null;
  return (
    <Notice tone="info">
      Sign-in code for now: 12345. Paid SMS is not connected yet. Google and Apple sign in a sandbox account until
      OAuth credentials are set.
    </Notice>
  );
}

function GoogleMark() {
  return (
    <svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true">
      <path fill="#4285F4" d="M17.64 9.2c0-.64-.06-1.25-.16-1.84H9v3.48h4.84a4.14 4.14 0 0 1-1.8 2.72v2.26h2.92c1.7-1.57 2.68-3.88 2.68-6.62z" />
      <path fill="#34A853" d="M9 18c2.43 0 4.47-.8 5.96-2.18l-2.92-2.26c-.8.54-1.84.86-3.04.86-2.34 0-4.32-1.58-5.02-3.7H.96v2.33A9 9 0 0 0 9 18z" />
      <path fill="#FBBC05" d="M3.98 10.72A5.4 5.4 0 0 1 3.7 9c0-.6.1-1.18.28-1.72V4.95H.96A9 9 0 0 0 0 9c0 1.45.35 2.82.96 4.05l3.02-2.33z" />
      <path fill="#EA4335" d="M9 3.58c1.32 0 2.5.45 3.44 1.35l2.58-2.58C13.46.89 11.43 0 9 0A9 9 0 0 0 .96 4.95l3.02 2.33C4.68 5.16 6.66 3.58 9 3.58z" />
    </svg>
  );
}

function AppleMark() {
  return (
    <svg width="16" height="18" viewBox="0 0 16 18" aria-hidden="true" fill="currentColor">
      <path d="M13.2 9.5c0-2.1 1.7-3.1 1.8-3.2-1-1.4-2.5-1.6-3-1.6-1.3-.1-2.5.8-3.1.8s-1.6-.7-2.7-.7c-1.4 0-2.7.8-3.4 2.1-1.5 2.5-.4 6.3 1 8.4.7 1 1.5 2.1 2.6 2.1 1 0 1.4-.7 2.7-.7s1.6.7 2.7.7 1.8-1 2.5-2c.8-1.1 1.1-2.2 1.1-2.3-.1 0-2.2-.8-2.2-3.6zM11.1 3.4c.6-.7 1-1.7.9-2.7-1 .1-2.1.6-2.7 1.4-.6.7-1.1 1.7-.9 2.6 1 .1 2-.5 2.7-1.3z" />
    </svg>
  );
}
