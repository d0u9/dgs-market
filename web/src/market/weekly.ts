import type { Bar } from "./model";
import { dayAt, dayOf } from "./time";

// weekOf is the Monday of a date's week, Monday to Sunday.
export function weekOf(date: string): string {
  const t = dayAt(date);
  t.setUTCDate(t.getUTCDate() - ((t.getUTCDay() + 6) % 7));
  return dayOf(t);
}

const known = (v: number | null): v is number => v !== null;

function mergeWeek(day: string, days: readonly Bar[]): Bar {
  const values = (k: "open" | "high" | "low" | "close" | "volume") =>
    days.map((d) => d[k]).filter(known);
  const highs = values("high");
  const lows = values("low");
  const volumes = values("volume");
  return {
    day,
    open: values("open")[0] ?? null,
    high: highs.length ? Math.max(...highs) : null,
    low: lows.length ? Math.min(...lows) : null,
    close: values("close").at(-1) ?? null,
    volume: volumes.length ? volumes.reduce((a, b) => a + b) : null,
  };
}

// weeklyBars merges daily bars into one bar a week, named by its Monday.
// Holidays are not filled in, and a week without bars has none.
export function weeklyBars(days: readonly Bar[]): Bar[] {
  const weeks = new Map<string, Bar[]>();
  for (const d of days) {
    const monday = weekOf(d.day);
    const week = weeks.get(monday);
    if (week) week.push(d);
    else weeks.set(monday, [d]);
  }
  return Array.from(weeks, ([monday, week]) => mergeWeek(monday, week));
}
