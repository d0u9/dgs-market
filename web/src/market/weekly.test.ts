import { expect, it } from "vitest";
import type { Bar } from "./model";
import { weeklyBars } from "./weekly";
import vectors from "./weekly.vectors.json";

type Row = [string, ...(number | null)[]];
const cases = vectors.cases as unknown as { name: string; days: Row[]; weeks: Row[] }[];
const bar = ([day, open, high, low, close, volume]: Row) =>
  ({ day, open, high, low, close, volume }) as Bar;

it.each(cases)("$name", ({ days, weeks }) => {
  expect(weeklyBars(days.map(bar))).toEqual(weeks.map(bar));
});
