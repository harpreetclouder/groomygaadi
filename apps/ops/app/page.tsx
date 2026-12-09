const OPS_MODULES = [
  {
    id: "bookings",
    name: "Bookings board",
    sprint: "Sprint 2",
    status: "Scheduled",
    description:
      "Live booking intake queue, slot verification, customer contact lookup, and cancellation handling.",
  },
  {
    id: "dispatch",
    name: "Dispatch",
    sprint: "Sprint 2",
    status: "Scheduled",
    description:
      "Mechanic assignment by zone and skill, shift capacity tracking, and doorstep ETA monitoring.",
  },
  {
    id: "workshop",
    name: "Workshop intake & job cards",
    sprint: "Sprint 4",
    status: "Planned",
    description:
      "Bay check-in, digital job cards, parts requisition, estimate approvals, and quality sign-off.",
  },
  {
    id: "zones",
    name: "Serviceability zones",
    sprint: "Sprint 2",
    status: "Scheduled",
    description:
      "Pin-code coverage rules, slot capacity windows, and city-level service availability controls.",
  },
] as const;

export default function OpsHome() {
  return (
    <div id="overview" className="flex flex-col gap-5">
      <section className="rounded-sm border border-line bg-surface p-4">
        <div className="flex flex-wrap items-baseline justify-between gap-2 border-b border-line-subtle pb-3">
          <div>
            <p className="type-label text-fg-accent">Control Console · Pre-Launch Shell</p>
            <h1 className="mt-1 font-display type-title-l text-fg">
              Operations &amp; Workshop Control
            </h1>
          </div>
          <span className="rounded-xs border border-line bg-surface-sunken px-2 py-0.5 type-label text-fg-secondary">
            Sprints 2 &amp; 4
          </span>
        </div>
        <p className="mt-3 max-w-3xl type-body-s text-fg-secondary">
          Compact instrument shell for operations coordinators and workshop leads. Core bookings,
          dispatch, and serviceability tools open in Sprint 2; workshop intake and job card
          workflows follow in Sprint 4. No live operational data is connected yet.
        </p>
      </section>

      <section aria-label="Operational modules" className="grid gap-3 md:grid-cols-2">
        {OPS_MODULES.map((mod) => (
          <article
            key={mod.id}
            id={mod.id}
            className="flex flex-col justify-between gap-3 rounded-sm border border-line bg-surface p-4"
          >
            <div className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between gap-2">
                <h2 className="type-title-s font-semibold text-fg">{mod.name}</h2>
                <span className="rounded-xs border border-line bg-surface-sunken px-2 py-0.5 type-label text-fg-secondary">
                  {mod.sprint} · {mod.status}
                </span>
              </div>
              <p className="type-body-s text-fg-secondary">{mod.description}</p>
            </div>
            <div className="border-t border-line-subtle pt-2.5 type-label text-fg-tertiary">
              Module inactive — awaiting {mod.sprint} backend APIs
            </div>
          </article>
        ))}
      </section>
    </div>
  );
}
