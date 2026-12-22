import type { Thing } from "@d0u9/keepsync";

// The shapes the server sends. internal/market in the server owns them; its
// TestPageShapes checks that the fields here are the same.

export interface Quote {
  id: string;
  name: string;
  category: "stock" | "index" | "currency" | "commodity" | "bond" | "crypto" | "other";
  symbol: string;
  pair: { base: string; quote: string } | null;
  currency: string | null;
  timezone: string;
  price: number | null;
  previous_close: number | null;
  day_open: number | null;
  day_high: number | null;
  day_low: number | null;
  day_volume: number | null;
  high_52w: number | null;
  low_52w: number | null;
  as_of: string | null;
  session: { start: string; end: string } | null;
  link: string | null; // a page about it that people can open
  stale: boolean;
}

// Bar is one trading day, or one week named by its Monday.
export interface Bar {
  day: string; // YYYY-MM-DD in the exchange's time zone
  open: number | null;
  high: number | null;
  low: number | null;
  close: number | null;
  volume: number | null;
}

export type Point = [time: string, value: number | null]; // null is a gap

export interface DayLine {
  base: number | null; // the price the day's change is measured from
  points: readonly Point[];
}

// Line is one instrument's small charts, in finished intervals.
export interface Line {
  id: string;
  day: DayLine;
  week: readonly Point[];
  stale: boolean;
}

export interface Items<T> {
  items: T[];
}

// Bars are one instrument's completed trading days, oldest first.
export interface Bars {
  items: Bar[];
  stale: boolean;
}

export const quotes: Thing<Items<Quote>> = { name: "quotes" };
export const lines: Thing<Items<Line>> = { name: "lines" };
export const bars = (id: string): Thing<Bars> => ({ name: `bars/${id}` });
