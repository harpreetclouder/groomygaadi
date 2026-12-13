import { cn } from "@groomygaadi/ui";

/**
 * Header logo (GrooMyGaadi-Logo/README.md).
 * WebP is transparent so it sits on the blurred header. PNG is the reduced-motion still.
 * Light and dark follow html[data-theme], which the theme boot script sets before first paint.
 */
export function Wordmark({ className }: { className?: string }) {
  return (
    <span className={cn("gg-wordmark", className)}>
      <picture className="gg-wordmark-light">
        <source media="(prefers-reduced-motion: reduce)" srcSet="/brand/GrooMyGaadi-AMG-Light.png" />
        <img src="/brand/GrooMyGaadi-AMG-Light.webp" alt="" width={616} height={128} decoding="async" />
      </picture>
      <picture className="gg-wordmark-dark">
        <source media="(prefers-reduced-motion: reduce)" srcSet="/brand/GrooMyGaadi-AMG-Dark.png" />
        <img src="/brand/GrooMyGaadi-AMG-Dark.webp" alt="" width={616} height={128} decoding="async" />
      </picture>
    </span>
  );
}
