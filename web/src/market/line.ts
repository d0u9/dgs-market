import type { DayLine, Line, Point, Quote } from "./model";
import { inverse } from "./quote";

// lineOf finds an instrument's small charts.
export const lineOf = (lines: readonly Line[] | undefined, id: string) =>
  lines?.find((l) => l.id === id);

// withPrice adds the price now, which a line of finished intervals leaves out.
function withPrice(points: readonly Point[], q: Quote): readonly Point[] {
  const last = points.at(-1);
  if (q.price === null || q.as_of === null) return points;
  if (last && Date.parse(last[0]) >= Date.parse(q.as_of)) return points;
  return [...points, [q.as_of, q.price]];
}

// dayLine is the trading day so far. While the line's base is not the quote's
// previous close, the two are about different days, and the price stays out.
export function dayLine({ day }: Line, q: Quote): DayLine {
  const same = day.base === q.previous_close;
  return { points: same ? withPrice(day.points, q) : day.points, base: day.base };
}

// weekLine is the last seven days in the same form, against their first price.
export function weekLine({ week }: Line, q: Quote): DayLine {
  const points = withPrice(week, q);
  return { points, base: points.find(([, v]) => v !== null)?.[1] ?? null };
}

// rises says whether a line ends at its base or above it.
export function rises({ points, base }: DayLine): boolean {
  const last = points.filter(([, v]) => v !== null).at(-1)?.[1] ?? null;
  return last === null || base === null || last >= base;
}

// invertLine is a pair's line quoted the other way round.
export function invertLine(line: Line): Line {
  const turn = (points: readonly Point[]) => points.map(([t, v]): Point => [t, inverse(v)]);
  return {
    ...line,
    day: { base: inverse(line.day.base), points: turn(line.day.points) },
    week: turn(line.week),
  };
}
