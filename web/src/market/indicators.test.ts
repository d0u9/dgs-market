import { expect, it, test } from "vitest";
import { ema, impulse, macd, type Values } from "./indicators";
import data from "./indicators.vectors.json";

interface Vectors {
  ema: { name: string; n: number; values: Values; want: Values }[];
  impulse: { closes: Values; macd: Values; signal: Values; histogram: Values; state: unknown[] };
}
const vectors: Vectors = data;
const near = (v: Values) => v.map((x) => (x === null ? null : expect.closeTo(x, 6)));

it.each(vectors.ema)("ema: $name", ({ n, values, want }) => {
  expect(ema(values, n)).toEqual(near(want));
});

test("macd and impulse follow the vectors", () => {
  const { closes, ...want } = vectors.impulse;
  const got = macd(closes);
  expect(got.macd).toEqual(near(want.macd));
  expect(got.signal).toEqual(near(want.signal));
  expect(got.histogram).toEqual(near(want.histogram));
  expect(impulse(ema(closes, 13), got.histogram)).toEqual(want.state);
  expect(new Set(want.state)).toEqual(new Set([null, "bullish", "bearish", "neutral"]));
});
