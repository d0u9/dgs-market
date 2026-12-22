import { expect, test } from "vitest";
import { dayLine, invertLine, rises, weekLine } from "./line";
import type { Line, Quote } from "./model";
import { invert } from "./quote";

const t = (minute: string) => `2030-01-04T14:${minute}:00Z`;
const line: Line = {
  id: "aaa",
  day: {
    base: 10,
    points: [
      [t("30"), 11],
      [t("35"), 12],
    ],
  },
  week: [
    [t("00"), null],
    [t("30"), 16],
  ],
  stale: false,
};
const quote = { price: 8, previous_close: 10, as_of: t("37"), pair: null } as Quote;

test("the price now ends the line", () => {
  expect(dayLine(line, quote)).toEqual({ points: [...line.day.points, [t("37"), 8]], base: 10 });
  expect(rises(dayLine(line, quote))).toBe(false);
  expect(weekLine(line, quote)).toEqual({ points: [...line.week, [t("37"), 8]], base: 16 });
});

test("a price of another day, an older one or none stays out", () => {
  const same = { points: line.day.points, base: 10 };
  expect(dayLine(line, { ...quote, previous_close: 12 })).toEqual(same);
  expect(dayLine(line, { ...quote, as_of: t("35") })).toEqual(same);
  expect(dayLine(line, { ...quote, price: null })).toEqual(same);
  expect(rises(same)).toBe(true);
});

test("a swapped line still takes its quote's price", () => {
  const got = dayLine(invertLine(line), invert({ ...quote, previous_close: 10 }));
  expect(got.base).toBe(0.1);
  expect(got.points.at(-1)).toEqual([t("37"), 0.125]);
});
