import type { Bar, Quote } from "./model";
import { trading } from "./quote";
import { isoDate } from "./time";
import { weekOf } from "./weekly";

// withToday adds the day in progress, which the bars leave out, from the
// quote. The bars come back as they are when they already hold that day or
// the quote has no price yet.
export function withToday(days: readonly Bar[], ins: Quote): readonly Bar[] {
  if (ins.price === null || ins.as_of === null) return days;
  // A price from after a session, such as a rate quoted on a weekend, still
  // belongs to that session's day.
  const start = ins.session?.start;
  const asOf = Date.parse(ins.as_of);
  const from = start ? Date.parse(start) : asOf;
  const day = isoDate(Math.min(from, asOf), ins.timezone);
  const last = days.at(-1);
  if (last && last.day >= day) return days;
  const today: Bar = {
    day,
    open: ins.day_open,
    high: ins.day_high,
    low: ins.day_low,
    close: ins.price,
    volume: ins.day_volume,
  };
  return [...days, today];
}

// inProgress reports whether the last of the days, or the week it is in, can
// still change.
export function inProgress(
  ins: Quote,
  days: readonly Bar[],
  weekly: boolean,
  now: number,
): boolean {
  const last = days.at(-1)?.day;
  if (!last) return false;
  const today = isoDate(now, ins.timezone);
  if (weekly) return weekOf(last) === weekOf(today);
  return last === today && (ins.session === null || trading(ins, now));
}
