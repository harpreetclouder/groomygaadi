import { cn } from "./cn";

export interface SkeletonProps {
  className?: string;
  /** Announced once to assistive tech. The block itself is decorative. */
  label?: string;
}

/** Loading placeholder. Static under reduced motion (theme.css). Callers size it to the final layout. */
export function Skeleton({ className, label = "Loading" }: SkeletonProps) {
  return (
    <div aria-busy="true" className={cn("animate-skeleton rounded-xs border border-line bg-surface-sunken", className)}>
      <span className="sr-only">{label}</span>
    </div>
  );
}
