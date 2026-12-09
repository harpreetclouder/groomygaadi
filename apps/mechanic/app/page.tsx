const WORKFLOW_ACTIONS = [
  {
    id: "jobs",
    title: "Jobs",
    actionLabel: "Open assigned jobs",
    detail: "Doorstep job queue, arrival check-in, and offline outbox sync.",
    sprint: "Sprint 3",
  },
  {
    id: "inspections",
    title: "Inspections",
    actionLabel: "Start vehicle inspection",
    detail: "Structured 40-point checklist, photo capture, and parts sign-off.",
    sprint: "Sprint 3",
  },
  {
    id: "profile",
    title: "Profile",
    actionLabel: "View partner profile",
    detail: "Shift availability, assigned service zone, and payout ledger.",
    sprint: "Sprint 3",
  },
] as const;

export default function MechanicHome() {
  return (
    <div className="flex flex-col gap-6">
      <section
        aria-labelledby="mechanic-status-heading"
        className="rounded-md border-2 border-line-strong bg-surface p-5"
      >
        <p className="type-label text-fg-accent">Field Status · Sprint 3</p>
        <h1 id="mechanic-status-heading" className="mt-2 font-display type-title-l text-fg">
          Mechanic job dispatch and inspection workflows open in Sprint 3
        </h1>
        <p className="mt-2 type-body text-fg-secondary">
          This outdoor high-contrast shell is ready for sunlight legibility and glove-friendly touch
          targets. Live job dispatch, inspection capture, and offline outbox sync are not yet
          active.
        </p>

        <div className="mt-5 flex flex-col gap-3 sm:flex-row">
          <button
            type="button"
            disabled
            className="inline-flex min-h-[48px] w-full items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-5 py-3 type-label font-semibold text-fg-on-accent disabled:cursor-not-allowed disabled:opacity-60 sm:w-auto"
          >
            Sign in to shift (Sprint 3)
          </button>
          <button
            type="button"
            disabled
            className="inline-flex min-h-[48px] w-full items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-5 py-3 type-label font-semibold text-fg disabled:cursor-not-allowed disabled:opacity-60 sm:w-auto"
          >
            Check offline outbox (Sprint 3)
          </button>
        </div>
      </section>

      <section aria-label="Mechanic workflow modules" className="flex flex-col gap-4">
        {WORKFLOW_ACTIONS.map((item) => (
          <article
            key={item.id}
            id={item.id}
            className="flex flex-col gap-3 rounded-md border-2 border-line-strong bg-surface p-5"
          >
            <div className="flex items-center justify-between gap-2">
              <h2 className="type-title-m font-semibold text-fg">{item.title}</h2>
              <span className="rounded-xs border-2 border-line-strong bg-canvas px-2.5 py-1 type-label text-fg">
                {item.sprint}
              </span>
            </div>
            <p className="type-body text-fg-secondary">{item.detail}</p>
            <button
              type="button"
              disabled
              className="mt-1 inline-flex min-h-[48px] w-full items-center justify-between rounded-sm border-2 border-line-strong bg-canvas px-4 py-3 text-left type-label font-semibold text-fg disabled:cursor-not-allowed disabled:opacity-60"
            >
              <span>{item.actionLabel}</span>
              <span aria-hidden="true">→</span>
            </button>
          </article>
        ))}
      </section>
    </div>
  );
}
