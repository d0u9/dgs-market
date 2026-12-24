import type { Bar, Quote } from "./model";
import { trading } from "./quote";
import { isoDate } from "./time";
import { weekOf } from "./weekly";

// withToday adds the day in progress, which the bars leave out, from the
// quote. The bars come back as they are when they already hold that day or
// the quote has no price yet. Without a previous close it is not known whether
// the last bar is of the day before, and the two are not joined.
export function withToday(days: readonly Bar[], ins: Quote): readonly Bar[] {
  if (ins.price === null || ins.as_of === null || ins.previous_close === null) return days;
  const day = isoDate(dayTime(ins, Date.parse(ins.as_of)), ins.timezone);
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

// dayTime is a time on the day a price belongs to. A price from after a session,
// such as a rate quoted on a weekend, still belongs to that session's day, and that
// is the date of its middle: some sessions start on the evening before.
function dayTime({ session }: Quote, asOf: number): number {
  if (!session || asOf < Date.parse(session.start)) return asOf;
  return (Date.parse(session.start) + Date.parse(session.end)) / 2;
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
