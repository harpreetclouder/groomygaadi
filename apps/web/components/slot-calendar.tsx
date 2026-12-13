"use client";

export const LAUNCH_ZONE_ID = "01960000-0000-7000-8000-000000000501";
export const LAUNCH_DATE = "2027-01-05";
export const SLOT_FETCH_DAYS = 14;
export const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

export type SlotOption = {
  slot_start: string;
  slot_end: string;
  status: "AVAILABLE" | "FULL" | "CUTOFF";
  remaining_hint?: number | null;
};

export type SlotDay = {
  date: string;
  slots: SlotOption[];
};

export function formatTimeIST(iso: string): string {
  return new Date(iso).toLocaleTimeString("en-IN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: true,
    timeZone: "Asia/Kolkata",
  });
}

export function istToday(): string {
  return new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Kolkata" });
}

export function firstBookableDate(): string {
  const today = istToday();
  return today > LAUNCH_DATE ? today : LAUNCH_DATE;
}

export function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

export function ymd(year: number, month: number, day: number): string {
  return `${year}-${pad2(month)}-${pad2(day)}`;
}

export function parseYmd(date: string): { year: number; month: number; day: number } {
  const [year = 0, month = 1, day = 1] = date.split("-").map(Number);
  return { year, month, day };
}

export function addDays(date: string, days: number): string {
  const { year, month, day } = parseYmd(date);
  const next = new Date(Date.UTC(year, month - 1, day + days));
  return ymd(next.getUTCFullYear(), next.getUTCMonth() + 1, next.getUTCDate());
}

export function daysInMonth(year: number, month: number): number {
  return new Date(Date.UTC(year, month, 0)).getUTCDate();
}

export function weekdayOf(date: string): number {
  const { year, month, day } = parseYmd(date);
  return new Date(Date.UTC(year, month - 1, day)).getUTCDay();
}

export function monthLabel(year: number, month: number): string {
  return new Date(Date.UTC(year, month - 1, 1)).toLocaleDateString("en-IN", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  });
}

export async function loadSlotDays(zoneId: string, from: string, to: string): Promise<SlotDay[]> {
  const days: SlotDay[] = [];
  let cursor = from;
  while (cursor <= to) {
    const chunkEnd = addDays(cursor, SLOT_FETCH_DAYS - 1);
    const end = chunkEnd < to ? chunkEnd : to;
    const res = await fetch(
      `/api/v1/public/slots?zone_id=${encodeURIComponent(zoneId)}&from_date=${cursor}&to_date=${end}`,
      { cache: "no-store" },
    );
    const json = (await res.json()) as { days?: SlotDay[]; detail?: string };
    if (!res.ok) {
      throw new Error(json.detail ?? "Could not load arrival windows.");
    }
    days.push(...(json.days ?? []));
    cursor = addDays(end, 1);
  }
  return days;
}

export function availableSlots(days: SlotDay[], date: string): SlotOption[] {
  return (days.find((day) => day.date === date)?.slots ?? []).filter((slot) => slot.status === "AVAILABLE");
}

export function SlotCalendar({
  days,
  selectedDay,
  selectedSlot,
  calendarYear,
  calendarMonth,
  onShiftMonth,
  onSelectDay,
  onSelectSlot,
}: {
  days: SlotDay[];
  selectedDay: string;
  selectedSlot: SlotOption | null;
  calendarYear: number;
  calendarMonth: number;
  onShiftMonth: (delta: number) => void;
  onSelectDay: (date: string) => void;
  onSelectSlot: (slot: SlotOption) => void;
}) {
  const firstOpen = firstBookableDate();
  const launchMonth = firstOpen.slice(0, 7);
  const visibleMonth = `${calendarYear}-${pad2(calendarMonth)}`;
  const canGoPrev = visibleMonth > launchMonth;
  const slotsByDate = new Map<string, SlotOption[]>();
  for (const day of days) {
    slotsByDate.set(
      day.date,
      (day.slots ?? []).filter((slot) => slot.status === "AVAILABLE"),
    );
  }
  const activeDaySlots = slotsByDate.get(selectedDay) ?? [];
  const total = daysInMonth(calendarYear, calendarMonth);
  const leading = weekdayOf(ymd(calendarYear, calendarMonth, 1));
  const cells: Array<{ date: string; inMonth: boolean }> = [];
  for (let i = 0; i < leading; i += 1) {
    cells.push({ date: "", inMonth: false });
  }
  for (let day = 1; day <= total; day += 1) {
    cells.push({ date: ymd(calendarYear, calendarMonth, day), inMonth: true });
  }

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <div className="grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2">
        <button
          type="button"
          disabled={!canGoPrev}
          onClick={() => onShiftMonth(-1)}
          className="h-control-l cursor-pointer rounded-xs border border-line bg-canvas px-3 type-body-s text-fg disabled:cursor-not-allowed disabled:text-fg-disabled focus-visible:focus-ring md:h-control-m"
        >
          Previous
        </button>
        <p className="min-w-0 text-center type-title-s">{monthLabel(calendarYear, calendarMonth)}</p>
        <button
          type="button"
          onClick={() => onShiftMonth(1)}
          className="h-control-l cursor-pointer rounded-xs border border-line bg-canvas px-3 type-body-s text-fg focus-visible:focus-ring md:h-control-m"
        >
          Next
        </button>
      </div>

      <div className="grid min-w-0 grid-cols-7 gap-1">
        {WEEKDAYS.map((label) => (
          <p key={label} className="truncate py-1 text-center type-label text-fg-tertiary">
            <span className="sr-only">{label}</span>
            <span className="sm:hidden" aria-hidden="true">
              {label.slice(0, 1)}
            </span>
            <span className="hidden sm:inline" aria-hidden="true">
              {label}
            </span>
          </p>
        ))}
        {cells.map((cell, index) => {
          if (!cell.inMonth) {
            return <div key={`pad-${index}`} className="h-control-l md:h-control-m" />;
          }
          const openCount = slotsByDate.get(cell.date)?.length ?? 0;
          const bookable = cell.date >= firstOpen && openCount > 0;
          const selected = selectedDay === cell.date;
          return (
            <button
              key={cell.date}
              type="button"
              disabled={!bookable}
              onClick={() => onSelectDay(cell.date)}
              className={`h-control-l w-full min-w-0 rounded-xs border px-0.5 type-readout-s transition-colors focus-visible:focus-ring md:h-control-m ${
                !bookable
                  ? "cursor-not-allowed border-line bg-surface-sunken text-fg-disabled"
                  : selected
                    ? "border-accent-edge bg-accent text-fg-on-accent font-semibold"
                    : "cursor-pointer border-line bg-canvas text-fg hover:border-line-emphasis"
              }`}
            >
              {Number(cell.date.slice(8))}
            </button>
          );
        })}
      </div>

      {selectedDay ? (
        <p className="type-body-s text-fg-secondary">
          {new Date(`${selectedDay}T00:00:00+05:30`).toLocaleDateString("en-IN", {
            weekday: "long",
            day: "numeric",
            month: "long",
            timeZone: "Asia/Kolkata",
          })}
        </p>
      ) : null}

      {activeDaySlots.length === 0 ? (
        <p className="type-body-s text-fg-secondary">No open windows on this date. Booked times stay hidden.</p>
      ) : (
        <div className="grid min-w-0 grid-cols-1 gap-2 sm:grid-cols-2 sm:gap-3">
          {activeDaySlots.map((slot) => {
            const isSelected = selectedSlot?.slot_start === slot.slot_start;
            return (
              <button
                key={slot.slot_start}
                type="button"
                onClick={() => onSelectSlot(slot)}
                className={`flex min-h-control-l w-full min-w-0 flex-col items-start gap-1 rounded-xs border p-3 text-left transition-colors focus-visible:focus-ring ${
                  isSelected
                    ? "border-accent-edge bg-surface-accent text-fg"
                    : "cursor-pointer border-line-strong bg-canvas text-fg hover:border-accent"
                }`}
              >
                <span className="type-readout-s font-semibold whitespace-nowrap">
                  {formatTimeIST(slot.slot_start)} – {formatTimeIST(slot.slot_end)}
                </span>
                <span className="type-caption text-fg-tertiary">Open</span>
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
