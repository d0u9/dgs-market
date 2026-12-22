import { expect, test } from "vitest";
import type { Quote } from "./model";
import { groupOf, invertBars, position } from "./quote";

test("a swapped bar's high is the inverse of its low", () => {
  const bar = { day: "2030-01-02", open: null, high: 4, low: 2, close: 2.5, volume: null };
  expect(invertBars([bar])).toEqual([{ ...bar, high: 0.5, low: 0.25, close: 0.4 }]);
});

test.each([
  ["index", "stocks"],
  ["currency", "rates"],
  ["bond", "others"],
] as const)("%s belongs to %s", (category, group) => {
  expect(groupOf({ category } as Quote)).toBe(group);
});

test("a position is kept within its low and high", () => {
  expect(position(15, 10, 20)).toBe(50);
  expect(position(25, 10, 20)).toBe(100);
  expect(position(10, 10, 10)).toBeNull();
  expect(position(null, 10, 20)).toBeNull();
});
