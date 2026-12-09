/**
 * Every price in the seed is draft business data (ADR-014). Any screen that shows a price says so,
 * so draft numbers are never presented as an offer.
 */
export function DraftPricingNotice() {
  return (
    <p className="type-label inline-flex items-center gap-2 border border-status-attention-border bg-status-attention-bg px-2.5 py-1 text-status-attention-fg">
      Draft pricing · not for launch
    </p>
  );
}
