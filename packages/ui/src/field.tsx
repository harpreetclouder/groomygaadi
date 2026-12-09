import { forwardRef, useId } from "react";
import type { InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from "react";
import { cn } from "./cn";

interface FieldCommon {
  label: string;
  hint?: string;
  error?: string;
  optional?: boolean;
}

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

const controlClass =
  "h-control-l w-full rounded-xs border bg-surface px-3.5 text-body text-fg placeholder:text-fg-tertiary " +
  "md:h-control-m focus-visible:focus-ring focus:border-line-emphasis disabled:bg-surface-sunken disabled:text-fg-disabled";

export interface TextFieldProps extends InputHTMLAttributes<HTMLInputElement>, FieldCommon {}

/** Text input with a visible label. The placeholder is never the label (DESIGN_SYSTEM §6.3). */
export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { label, hint, error, optional, id, className, ...rest },
  ref,
) {
  const generated = useId();
  const fieldId = id ?? generated;
  return (
    <FieldFrame fieldId={fieldId} label={label} hint={hint} error={error} optional={optional}>
      <input
        ref={ref}
        id={fieldId}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(fieldId, hint, error)}
        className={cn(controlClass, error ? "border-2 border-critical" : "border-line-strong", className)}
        {...rest}
      />
    </FieldFrame>
  );
});

export interface SelectFieldProps extends SelectHTMLAttributes<HTMLSelectElement>, FieldCommon {}

/** Native select for short lists. The platform picker is the most reliable choice on mobile. */
export const SelectField = forwardRef<HTMLSelectElement, SelectFieldProps>(function SelectField(
  { label, hint, error, optional, id, className, children, ...rest },
  ref,
) {
  const generated = useId();
  const fieldId = id ?? generated;
  return (
    <FieldFrame fieldId={fieldId} label={label} hint={hint} error={error} optional={optional}>
      <select
        ref={ref}
        id={fieldId}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(fieldId, hint, error)}
        className={cn(controlClass, "pr-8", error ? "border-2 border-critical" : "border-line-strong", className)}
        {...rest}
      >
        {children}
      </select>
    </FieldFrame>
  );
});
