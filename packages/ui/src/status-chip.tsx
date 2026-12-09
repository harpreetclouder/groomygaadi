import type { ReactNode } from "react";
import { cn } from "./cn";

export type StatusTone = "neutral" | "scheduled" | "active" | "attention" | "success" | "critical";

// Literal class strings so the Tailwind scanner keeps every token utility.
const toneClass: Record<StatusTone, string> = {
  neutral: "border-status-neutral-border bg-status-neutral-bg text-status-neutral-fg",
  scheduled: "border-status-scheduled-border bg-status-scheduled-bg text-status-scheduled-fg",
  active: "border-status-active-border bg-status-active-bg text-status-active-fg",
  attention: "border-status-attention-border bg-status-attention-bg text-status-attention-fg",
  success: "border-status-success-border bg-status-success-bg text-status-success-fg",
  critical: "border-status-critical-border bg-status-critical-bg text-status-critical-fg",
};

const glyphClass: Record<StatusTone, string> = {
  neutral: "text-status-neutral-glyph",
  scheduled: "text-status-scheduled-glyph",
  active: "text-status-active-glyph",
  attention: "text-status-attention-glyph",
  success: "text-status-success-glyph",
  critical: "text-status-critical-glyph",
};

/** Geometric glyphs (DESIGN_SYSTEM §6.12). Status is never colour alone: glyph plus text label. */
function Glyph({ tone }: { tone: StatusTone }) {
  const common = { width: 10, height: 10, viewBox: "0 0 10 10", "aria-hidden": true as const };
  switch (tone) {
    case "neutral":
      return (
        <svg {...common}>
          <rect x="1" y="4" width="8" height="2" fill="currentColor" />
        </svg>
      );
    case "scheduled":
      return (
        <svg {...common}>
          <circle cx="5" cy="5" r="3.5" fill="none" stroke="currentColor" strokeWidth="1.5" />
        </svg>
      );
    case "active":
      return (
        <svg {...common}>
          <circle cx="5" cy="5" r="3.5" fill="currentColor" />
        </svg>
      );
    case "attention":
      return (
        <svg {...common}>
          <path d="M5 0.8 L9.2 5 L5 9.2 L0.8 5 Z" fill="currentColor" />
        </svg>
      );
    case "success":
      return (
        <svg {...common}>
          <path d="M1.5 5.2 L4 7.6 L8.5 2.6" fill="none" stroke="currentColor" strokeWidth="1.6" />
        </svg>
      );
    case "critical":
      return (
        <svg {...common}>
          <path d="M2 2 L8 8 M8 2 L2 8" fill="none" stroke="currentColor" strokeWidth="1.6" />
        </svg>
      );
  }
}

export interface StatusChipProps {
  tone: StatusTone;
  children: ReactNode;
  className?: string;
}

export function StatusChip({ tone, children, className }: StatusChipProps) {
  return (
    <span
      className={cn(
        "inline-flex h-6 items-center gap-1.5 rounded-xs border px-2.5 font-ui text-[0.8125rem] font-semibold",
        toneClass[tone],
        className,
      )}
    >
      <span className={cn("inline-flex", glyphClass[tone])}>
        <Glyph tone={tone} />
      </span>
      {children}
    </span>
  );
}
