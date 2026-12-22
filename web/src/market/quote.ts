import type { Bar, Quote } from "./model";

// changePct is the change from the previous close in percent, or null.
export function changePct(ins: Quote): number | null {
  return pct(ins.price, ins.previous_close);
}

// pct is how far price is from base in percent, or null.
export function pct(price: number | null, base: number | null): number | null {
  if (price === null || base === null || base === 0) return null;
  return ((price - base) / base) * 100;
}

// trading reports whether now falls in the instrument's session.
export function trading(ins: Quote, now: number): boolean {
  const s = ins.session;
  return s !== null && Date.parse(s.start) <= now && now < Date.parse(s.end);
}

// pairLabel names a currency pair BASE/QUOTE.
export function pairLabel(p: NonNullable<Quote["pair"]>): string {
  return `${p.base}/${p.quote}`;
}

// inverse is a rate quoted the other way round.
export const inverse = (v: number | null) => (v === null || v === 0 ? null : 1 / v);

// invert is the instrument quoted the other way round: QUOTE/BASE.
export function invert(ins: Quote): Quote {
  const p = ins.pair;
  return {
    ...ins,
    pair: p && { base: p.quote, quote: p.base },
    currency: p ? p.base : ins.currency,
    price: inverse(ins.price),
    previous_close: inverse(ins.previous_close),
    day_open: inverse(ins.day_open),
    day_high: inverse(ins.day_low),
    day_low: inverse(ins.day_high),
    high_52w: inverse(ins.low_52w),
    low_52w: inverse(ins.high_52w),
  };
}

// delta is price less base, or null.
export const delta = (price: number | null, base: number | null) =>
  price === null || base === null ? null : price - base;

// invertBars are a pair's bars quoted the other way round.
export function invertBars(bars: readonly Bar[]): Bar[] {
  return bars.map((b) => ({
    ...b,
    open: inverse(b.open),
    high: inverse(b.low),
    low: inverse(b.high),
    close: inverse(b.close),
  }));
}

// Group is how displays sort instruments: shares and their indices, exchange
// rates, and everything else.
export const groups = ["stocks", "rates", "others"] as const;
export type Group = (typeof groups)[number];

export function groupOf(ins: Quote): Group {
  if (ins.category === "stock" || ins.category === "index") return "stocks";
  return ins.category === "currency" ? "rates" : "others";
}

// position is where price lies between low and high in percent, kept within
// them; null when one is unknown or there is no distance.
export function position(
  price: number | null,
  low: number | null,
  high: number | null,
): number | null {
  if (price === null || low === null || high === null || high <= low) return null;
  return Math.min(100, Math.max(0, ((price - low) / (high - low)) * 100));
}
