import { expect, test } from "vitest";
import type { Bar, Quote } from "./model";
import { inProgress, withToday } from "./today";

const bar = (day: string): Bar => ({ day, open: 1, high: 1, low: 1, close: 1, volume: 1 });
const quote = (over: Partial<Quote>) =>
  ({
    timezone: "America/New_York",
    session: null,
    as_of: "2030-01-04T01:00:00Z", // still the 3rd in New York
    price: 5,
    previous_close: 4,
    day_open: 4,
    day_high: 6,
    day_low: 3,
    day_volume: 70,
    ...over,
  }) as Quote;

test("the day in progress follows the completed bars, dated in the exchange's zone", () => {
  const got = withToday([bar("2030-01-02")], quote({}));
  expect(got.slice(1)).toEqual([
    { day: "2030-01-03", open: 4, high: 6, low: 3, close: 5, volume: 70 },
  ]);
  expect(withToday([], quote({}))).toHaveLength(1);
});

test("nothing is added for a day already there or without a price", () => {
  const days = [bar("2030-01-03")];
  expect(withToday(days, quote({}))).toBe(days);
  const before = [bar("2030-01-02")];
  expect(withToday(before, quote({ price: null }))).toBe(before);
  expect(withToday(before, quote({ as_of: null }))).toBe(before);
  // The day before is not sure, so the two are not joined.
  expect(withToday(before, quote({ previous_close: null }))).toBe(before);
});

test("a weekend quote belongs to the session before it", () => {
  const session = { start: "2030-01-04T00:00:00Z", end: "2030-01-04T23:59:00Z" };
  const rate = quote({ timezone: "Europe/London", as_of: "2030-01-06T02:32:00Z", session });
  expect(withToday([bar("2030-01-03")], rate).at(-1)?.day).toBe("2030-01-04");
  const days = [bar("2030-01-04")];
  expect(withToday(days, rate)).toBe(days);
  const early = quote({ timezone: "Europe/London", as_of: "2030-01-03T22:00:00Z", session });
  expect(withToday([bar("2030-01-02")], early).at(-1)?.day).toBe("2030-01-03");
});

test("a session from the evening before belongs to the day it ends on", () => {
  const session = { start: "2030-01-03T23:00:00Z", end: "2030-01-04T22:00:00Z" };
  for (const as_of of ["2030-01-03T23:30:00Z", "2030-01-04T15:00:00Z"])
    expect(withToday([bar("2030-01-03")], quote({ as_of, session })).at(-1)?.day).toBe(
      "2030-01-04",
    );
});

test("the last bar can change while its session or its week lasts", () => {
  const session = { start: "2030-01-04T14:30:00Z", end: "2030-01-04T21:00:00Z" };
  const during = Date.parse("2030-01-04T15:00:00Z");
  const after = Date.parse("2030-01-04T22:00:00Z");
  const days = [bar("2030-01-04")];
  expect(inProgress(quote({ session }), days, false, during)).toBe(true);
  expect(inProgress(quote({ session }), days, false, after)).toBe(false);
  expect(inProgress(quote({ session }), days, true, after)).toBe(true);
  expect(inProgress(quote({}), days, false, after)).toBe(true);
  expect(inProgress(quote({}), [bar("2030-01-03")], false, after)).toBe(false);
  expect(inProgress(quote({}), [], true, during)).toBe(false);
});
