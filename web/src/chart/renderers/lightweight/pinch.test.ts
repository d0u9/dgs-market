import { expect, it } from "vitest";
import { begin, pinched } from "./pinch";

// 300 px over bars 100 to 400, so one bar a pixel; the fingers are around bar 200.
const start = begin({ from: 100, to: 400 }, 300, { x: 100, apart: 50 });

it("spreading the fingers zooms around the bar between them", () => {
  expect(pinched(start, 300, { x: 100, apart: 100 })).toEqual({ from: 150, to: 300 });
});

it("the bar follows the fingers when they move", () => {
  expect(pinched(start, 300, { x: 160, apart: 50 })).toEqual({ from: 40, to: 340 });
});

it("fingers that meet do not zoom without end", () => {
  const { from, to } = pinched(start, 300, { x: 100, apart: 0 });
  expect(to - from).toBe(1500);
});
