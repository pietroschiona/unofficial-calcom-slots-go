// Shared oracle logic: freeze the clock, run Cal.com's getSlots, serialize slots.
import fs from "node:fs";

export type Scenario = {
  now: string;
  timeZone: string;
  inviteeDate: string;
  frequency: number;
  eventLength: number;
  minimumBookingNotice: number;
  offsetStart?: number;
  showOptimizedSlots?: boolean | null;
  dateRanges: { start: string; end: string }[];
  datesOutOfOffice?: Record<string, Record<string, unknown>>;
  datesOutOfOfficeTimeZone?: string;
};

type Deps = { dayjs: any; getSlots: (input: any) => any[] };

let currentNowMs = 0;
let frozen = false;
let depsPromise: Promise<Deps> | null = null;

/**
 * Replace Date before dayjs or slots.ts are loaded. The fake clock returns
 * currentNowMs, which getSlotItems sets to the scenario's `now`, so every
 * scenario sees the same instant it declares.
 */
function installFrozenClock(): void {
  if (frozen) return;
  frozen = true;
  const RealDate = Date;
  class FixedDate extends RealDate {
    constructor(...args: any[]) {
      if (args.length === 0) {
        super(currentNowMs);
      } else {
        super(...(args as [number]));
      }
    }
    static now() {
      return currentNowMs;
    }
  }
  (globalThis as any).Date = FixedDate;
}

async function loadDeps(): Promise<Deps> {
  installFrozenClock();
  if (!depsPromise) {
    depsPromise = (async () => {
      const { default: dayjs } = await import("@calcom/dayjs");
      const { default: getSlots } = await import("./upstream/slots");
      return { dayjs, getSlots };
    })();
  }
  return depsPromise;
}

export function loadScenario(path: string): Scenario {
  return JSON.parse(fs.readFileSync(path, "utf8")) as Scenario;
}

export async function getSlotItems(scenario: Scenario): Promise<Record<string, unknown>[]> {
  currentNowMs = Date.parse(scenario.now);
  const { dayjs, getSlots } = await loadDeps();
  const slots = getSlots({
    inviteeDate: dayjs.utc(scenario.inviteeDate).tz(scenario.timeZone),
    frequency: scenario.frequency,
    eventLength: scenario.eventLength,
    minimumBookingNotice: scenario.minimumBookingNotice,
    offsetStart: scenario.offsetStart ?? 0,
    showOptimizedSlots: scenario.showOptimizedSlots,
    datesOutOfOffice: scenario.datesOutOfOffice,
    datesOutOfOfficeTimeZone: scenario.datesOutOfOfficeTimeZone,
    dateRanges: scenario.dateRanges.map((r) => ({ start: dayjs.utc(r.start), end: dayjs.utc(r.end) })),
  });
  const out = slots.map((s: any) => {
    const item: Record<string, unknown> = { time: s.time.toISOString() };
    if (s.away) item.away = s.away;
    if (s.fromUser) item.fromUser = s.fromUser;
    if (s.toUser) item.toUser = s.toUser;
    if (s.reason) item.reason = s.reason;
    if (s.emoji) item.emoji = s.emoji;
    if (s.notes) item.notes = s.notes;
    if (s.showNotePublicly !== undefined) item.showNotePublicly = s.showNotePublicly;
    return item;
  });
  return out;
}

export async function render(scenario: Scenario): Promise<string> {
  return JSON.stringify(await getSlotItems(scenario));
}
