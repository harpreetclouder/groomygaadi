"use client";

import { useId, useState } from "react";
import { cn } from "./cn";

export interface OtpInputProps {
  label: string;
  value: string;
  onChange: (digits: string) => void;
  /** Fires once when the last digit arrives (auto-submit). The Verify button stays available too. */
  onComplete?: (digits: string) => void;
  error?: string;
  hint?: string;
  disabled?: boolean;
  autoFocus?: boolean;
  length?: number;
  id?: string;
}

/**
 * One real input (so paste, SMS autofill and screen readers work) drawn as six visual cells.
 * DESIGN_SYSTEM §6.5: six separate inputs break paste and autofill, so they are not used.
 */
export function OtpInput({
  label,
  value,
  onChange,
  onComplete,
  error,
  hint,
  disabled = false,
  autoFocus = false,
  length = 6,
  id: idProp,
}: OtpInputProps) {
  const generated = useId();
  const id = idProp ?? generated;
  const cells = Array.from({ length }, (_, i) => value[i] ?? "");
  const activeIndex = Math.min(value.length, length - 1);
  const describedBy = [hint && !error ? `${id}-hint` : null, error ? `${id}-error` : null].filter(Boolean).join(" ");
  const [focused, setFocused] = useState(autoFocus);

  return (
    <div className="flex flex-col gap-2">
      <label htmlFor={id} className="type-body-s font-semibold text-fg">
        {label}
      </label>
      <div className="relative w-max">
        <input
          id={id}
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          pattern={`[0-9]{${length}}`}
          maxLength={length}
          value={value}
          disabled={disabled}
          autoFocus={autoFocus}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy || undefined}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          onChange={(e) => {
            const digits = e.target.value.replace(/\D/g, "").slice(0, length);
            onChange(digits);
            if (digits.length === length) onComplete?.(digits);
          }}
          className="absolute inset-0 h-full w-full cursor-text opacity-0 disabled:cursor-not-allowed"
        />
        <div aria-hidden="true" className="pointer-events-none flex gap-2">
          {cells.map((digit, i) => {
            const active = focused && !disabled && i === activeIndex && !error;
            return (
              <span
                key={i}
                className={cn(
                  "type-readout-m gg-otp-cell",
                  digit && "is-full",
                  active && "is-active",
                  error && "is-error",
                  disabled && "bg-surface-sunken text-fg-disabled",
                )}
              >
                {digit || (active ? <span className="gg-otp-caret" /> : null)}
              </span>
            );
          })}
        </div>
      </div>
      {hint && !error ? (
        <p id={`${id}-hint`} className="type-body-s text-fg-secondary">
          {hint}
        </p>
      ) : null}
      {error ? (
        <p id={`${id}-error`} className="type-body-s text-fg-critical">
          <span aria-hidden="true">✕ </span>
          {error}
        </p>
      ) : null}
    </div>
  );
}
