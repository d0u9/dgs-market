// Values are indicator inputs or outputs, one per bar; null where unknown.
export type Values = readonly (number | null)[];

// ema is the exponential moving average over n known values. It starts with
// the mean of the first n, so it is null until there are enough. An unknown
// value gives null and leaves the average as it was.
export function ema(values: Values, n: number): (number | null)[] {
  let count = 0;
  let avg = 0;
  return values.map((v) => {
    if (v === null) return null;
    count++;
    avg += (v - avg) * (count <= n ? 1 / count : 2 / (n + 1));
    return count < n ? null : avg;
  });
}

const minus = (a: Values, b: Values): (number | null)[] =>
  a.map((v, i) => {
    const w = b[i] ?? null;
    return v === null || w === null ? null : v - w;
  });

export interface Macd {
  macd: (number | null)[];
  signal: (number | null)[];
  histogram: (number | null)[];
}

// macd is MACD(12, 26, 9) of closes.
export function macd(closes: Values): Macd {
  const line = minus(ema(closes, 12), ema(closes, 26));
  const signal = ema(line, 9);
  return { macd: line, signal, histogram: minus(line, signal) };
}

export type Impulse = "bullish" | "bearish" | "neutral";

// impulse is the Elder Impulse state of each bar: bullish when the trend
// (EMA 13) and the momentum (MACD histogram) both rise from the last known
// bar, bearish when both fall, otherwise neutral; null until both are known.
export function impulse(trend: Values, momentum: Values): (Impulse | null)[] {
  let last: { t: number; m: number } | null = null;
  return trend.map((t, i) => {
    const m = momentum[i] ?? null;
    if (t === null || m === null) return null;
    const prev = last;
    last = { t, m };
    if (!prev) return null;
    if (t > prev.t && m > prev.m) return "bullish";
    if (t < prev.t && m < prev.m) return "bearish";
    return "neutral";
  });
}
