import { expect, it } from "vitest";
import { closes, sideways } from "./finger";

it("a drag nearer to level than to upright moves the chart, a tremble does not", () => {
  expect(sideways(4, 5)).toBeNull();
  expect(sideways(-9, 7)).toBe(true); // 38 degrees: the library alone drops it
  expect(sideways(5, 12)).toBe(false);
});

it("a tap on the crosshair takes it away, also where bars are narrow", () => {
  const shown = { index: 40, x: 200 };
  expect(closes(shown, { index: 40, x: 230 })).toBe(true); // a wide bar
  expect(closes(shown, { index: 43, x: 205 })).toBe(true);
  expect(closes(shown, { index: 41, x: 217 })).toBe(false);
});
