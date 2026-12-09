import type { ReactNode } from "react";
import { cn } from "./cn";

export type NoticeTone = "info" | "success" | "critical";

const toneClass: Record<NoticeTone, string> = {
  info: "border-line bg-surface-sunken text-fg",
  success: "border-status-success-border bg-status-success-bg text-fg",
  critical: "border-critical bg-critical-surface text-fg",
};

export interface NoticeProps {
  tone?: NoticeTone;
  children: ReactNode;
  className?: string;
}

/** Inline message. Critical notices use role="alert" so errors are announced immediately (WCAG 4.1.3). */
export function Notice({ tone = "info", children, className }: NoticeProps) {
  return (
    <div
      role={tone === "critical" ? "alert" : "status"}
      className={cn("rounded-xs border px-4 py-3 type-body-s", toneClass[tone], className)}
    >
      {children}
    </div>
  );
}
