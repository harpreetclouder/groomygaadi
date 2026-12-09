import { cn } from "@groomygaadi/ui";

/**
 * Interim typographic wordmark (DESIGN_SYSTEM §1.3): "Groomy" in Newsreader italic, a marigold calibration tick,
 * and "GAADI" in expanded Archivo caps. The final logo is PRD decision B12.
 */
export function Wordmark({ className }: { className?: string }) {
  return (
    <span className={cn("inline-flex items-baseline text-[1.5rem] leading-none text-fg", className)}>
      <span className="sr-only">GroomyGaadi</span>
      <span aria-hidden="true" className="inline-flex items-baseline">
        <span className="font-display italic tracking-[-0.01em]">Groomy</span>
        <span className="mx-[0.1em] inline-block h-[0.67em] w-[0.05em] bg-accent" />
        <span className="font-ui text-[0.62em] font-semibold uppercase tracking-[0.08em] [font-stretch:125%]">
          GAADI
        </span>
      </span>
    </span>
  );
}
