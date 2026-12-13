"use client";

import { forwardRef, useId, useRef, useState } from "react";
import type { InputHTMLAttributes, ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from "react";
import { cn } from "./cn";
import type { Check } from "./validate";

interface FieldCommon {
  label: string;
  hint?: string;
  error?: string;
  optional?: boolean;
  /** Runs on blur, and again while a previous error is showing so a correction clears it. */
  check?: Check;
}

/** Shows `error` from the parent (submit or server). Local blur errors fill in when the parent has none. */
function useBlurCheck(check: Check | undefined, externalError?: string) {
  const [localError, setLocalError] = useState<string | undefined>();
  const touched = useRef(false);
  const invalid = useRef(false);
  const shown = externalError || localError;

  function apply(value: string) {
    if (!check) return;
    const next = check(value);
    invalid.current = Boolean(next);
    setLocalError(next);
  }

  return {
    shown,
    onBlur(value: string) {
      if (!check) return;
      touched.current = true;
      apply(value);
    },
    onChange(value: string) {
      if (!check) return;
      if (externalError || (touched.current && invalid.current)) {
        touched.current = true;
        apply(value);
      }
    },
  };
}

/** Shared filled-control class. Booking selects and notes use the same fill. */
export const fieldControlClass = "gg-field";
export const fieldSelectClass = "gg-field gg-field-select";
export const fieldTextareaClass = "gg-field gg-field-area";

/** Links hint and error text to the control. Callers never set aria-describedby by hand. */
function describedBy(fieldId: string, hint?: string, error?: string): string | undefined {
  const ids = [hint && !error ? `${fieldId}-hint` : null, error ? `${fieldId}-error` : null].filter(Boolean);
  return ids.length > 0 ? ids.join(" ") : undefined;
}

function FieldFrame({
  fieldId,
  label,
  hint,
  error,
  optional,
  children,
}: FieldCommon & { fieldId: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={fieldId} className="type-body-s font-semibold text-fg">
        {label}
        {optional ? <span className="ml-2 font-normal text-fg-tertiary">(optional)</span> : null}
      </label>
      {children}
      {hint && !error ? (
        <p id={`${fieldId}-hint`} className="type-body-s text-fg-secondary">
          {hint}
        </p>
      ) : null}
      {error ? (
        <p id={`${fieldId}-error`} className="type-body-s text-fg-critical">
          <span aria-hidden="true">✕ </span>
          {error}
        </p>
      ) : null}
    </div>
  );
}

export interface TextFieldProps extends InputHTMLAttributes<HTMLInputElement>, FieldCommon {}

/** Text input with a visible label. The placeholder is never the label (DESIGN_SYSTEM §6.3). */
export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { label, hint, error, optional, check, id, className, onBlur, onChange, ...rest },
  ref,
) {
  const generated = useId();
  const fieldId = id ?? generated;
  const checked = useBlurCheck(check, error);
  return (
    <FieldFrame fieldId={fieldId} label={label} hint={hint} error={checked.shown} optional={optional}>
      <input
        ref={ref}
        id={fieldId}
        aria-invalid={checked.shown ? true : undefined}
        aria-describedby={describedBy(fieldId, hint, checked.shown)}
        className={cn(fieldControlClass, checked.shown && "gg-field-invalid", className)}
        onBlur={(e) => {
          checked.onBlur(e.currentTarget.value);
          onBlur?.(e);
        }}
        onChange={(e) => {
          checked.onChange(e.currentTarget.value);
          onChange?.(e);
        }}
        {...rest}
      />
    </FieldFrame>
  );
});

export interface SelectFieldProps extends SelectHTMLAttributes<HTMLSelectElement>, FieldCommon {}

/** Native select for short lists. The platform picker is the most reliable choice on mobile. */
export const SelectField = forwardRef<HTMLSelectElement, SelectFieldProps>(function SelectField(
  { label, hint, error, optional, check, id, className, onBlur, onChange, children, ...rest },
  ref,
) {
  const generated = useId();
  const fieldId = id ?? generated;
  const checked = useBlurCheck(check, error);
  return (
    <FieldFrame fieldId={fieldId} label={label} hint={hint} error={checked.shown} optional={optional}>
      <select
        ref={ref}
        id={fieldId}
        aria-invalid={checked.shown ? true : undefined}
        aria-describedby={describedBy(fieldId, hint, checked.shown)}
        className={cn(fieldSelectClass, checked.shown && "gg-field-invalid", className)}
        onBlur={(e) => {
          checked.onBlur(e.currentTarget.value);
          onBlur?.(e);
        }}
        onChange={(e) => {
          checked.onChange(e.currentTarget.value);
          onChange?.(e);
        }}
        {...rest}
      >
        {children}
      </select>
    </FieldFrame>
  );
});

export interface TextAreaFieldProps extends TextareaHTMLAttributes<HTMLTextAreaElement>, FieldCommon {}

export const TextAreaField = forwardRef<HTMLTextAreaElement, TextAreaFieldProps>(function TextAreaField(
  { label, hint, error, optional, check, id, className, onBlur, onChange, ...rest },
  ref,
) {
  const generated = useId();
  const fieldId = id ?? generated;
  const checked = useBlurCheck(check, error);
  return (
    <FieldFrame fieldId={fieldId} label={label} hint={hint} error={checked.shown} optional={optional}>
      <textarea
        ref={ref}
        id={fieldId}
        aria-invalid={checked.shown ? true : undefined}
        aria-describedby={describedBy(fieldId, hint, checked.shown)}
        className={cn(fieldTextareaClass, checked.shown && "gg-field-invalid", className)}
        onBlur={(e) => {
          checked.onBlur(e.currentTarget.value);
          onBlur?.(e);
        }}
        onChange={(e) => {
          checked.onChange(e.currentTarget.value);
          onChange?.(e);
        }}
        {...rest}
      />
    </FieldFrame>
  );
});
