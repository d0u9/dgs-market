import { expect, test } from "vitest";
import { follow } from "./window";

const set = { range: { from: -0.5, to: 9.5 }, last: 9 };
const next = { range: { from: -0.5, to: 11.5 }, last: 11 };

test("a chart nobody moved shows all of the new data", () => {
  expect(follow({ from: -0.5, to: 9.5 }, set, next)).toEqual(next.range);
});

test("a moved chart keeps its zoom, and the last bar when it shows that", () => {
  expect(follow({ from: 5, to: 9.5 }, set, next)).toEqual({ from: 7, to: 11.5 });
  expect(follow({ from: 2, to: 6 }, set, next)).toEqual({ from: 2, to: 6 });
});

test("a new day begins with its own range", () => {
  const day = { range: { from: -0.5, to: 1.5 }, last: 1 };
  expect(follow({ from: 2, to: 6 }, set, day)).toEqual(day.range);
});
