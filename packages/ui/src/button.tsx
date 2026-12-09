import type { ButtonHTMLAttributes, ReactNode } from "react";
import { cn } from "./cn";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "destructive" | "strong";
export type ButtonSize = "s" | "m" | "l" | "xl";

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  /** Keeps the label and width, shows the tick progress bar, and blocks accidental double submits (ADR-009). */
  loading?: boolean;
  fullWidth?: boolean;
  icon?: ReactNode;
}

const base =
  "relative inline-flex select-none items-center justify-center gap-2 overflow-hidden rounded-xs font-ui font-semibold " +
  "tracking-[0.01em] transition-colors duration-(--gg-dur-fast) ease-standard focus-visible:focus-ring " +
  "disabled:cursor-not-allowed disabled:border-dashed disabled:border-line disabled:bg-surface-sunken disabled:text-fg-disabled";

const variants: Record<ButtonVariant, string> = {
  primary: "border border-accent-edge bg-accent text-fg-on-accent hover:bg-accent-hover active:translate-y-px active:bg-accent-pressed",
  secondary: "border border-line-emphasis bg-transparent text-fg hover:bg-surface-sunken active:bg-line-subtle",
  ghost: "border border-transparent bg-transparent text-fg hover:underline hover:underline-offset-4",
  destructive: "border border-critical bg-critical text-surface hover:bg-critical-hover",
  strong: "border border-surface-inverse bg-surface-inverse text-fg-inverse hover:opacity-90",
};

const sizes: Record<ButtonSize, string> = {
  s: "h-control-s px-3 text-body-s",
  m: "h-control-m px-4 text-body-s",
  l: "h-control-l px-5 text-body",
  xl: "h-control-xl px-6 text-body-l",
};

export function Button({
  variant = "primary",
  size = "m",
  loading = false,
  fullWidth = false,
  icon,
  disabled,
  className,
  children,
  type = "button",
  ...rest
}: ButtonProps) {
  const isDisabled = disabled || loading;
  return (
    <button
      type={type}
      disabled={isDisabled}
      aria-busy={loading || undefined}
      className={cn(base, variants[variant], sizes[size], fullWidth && "w-full", className)}
      {...rest}
    >
      {icon}
      <span>{children}</span>
      {loading ? (
        <span aria-hidden="true" className="absolute inset-x-0 bottom-0 h-0.5 animate-tick-progress bg-current opacity-70" />
      ) : null}
    </button>
  );
}
