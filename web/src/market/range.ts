import { dayAt, dayOf } from "./time";

// Ranges are the periods a row can show; 1D is today's session.
export const ranges = ["1D", "1W", "1M", "3M", "6M", "YTD", "1Y", "5Y", "10Y", "All"] as const;
export type Range = (typeof ranges)[number];
export type PastRange = Exclude<Range, "1D">;

// back is how far each fixed range reaches: years, months, days.
const back: Record<Exclude<PastRange, "YTD" | "All">, [number, number, number]> = {
  "1W": [0, 0, 7],
  "1M": [0, 1, 0],
  "3M": [0, 3, 0],
  "6M": [0, 6, 0],
  "1Y": [1, 0, 0],
  "5Y": [5, 0, 0],
  "10Y": [10, 0, 0],
};

// rangeStart is the first date a range covers, counted back from the last
// bar's date; null covers every bar.
export function rangeStart(last: string, range: PastRange): string | null {
  if (range === "All") return null;
  if (range === "YTD") return `${last.slice(0, 4)}-01-01`;
  const [y, m, d] = back[range];
  const t = dayAt(last);
  const [year, month] = [t.getUTCFullYear() - y, t.getUTCMonth() - m];
  // A month without that day, such as February 31, ends the count at its last.
  const longest = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  t.setUTCFullYear(year, month, Math.min(t.getUTCDate(), longest) - d);
  return dayOf(t);
}
