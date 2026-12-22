import { expect, it } from "vitest";
import { sideways } from "./finger";

it("a drag nearer to level than to upright moves the chart, a tremble does not", () => {
  expect(sideways(4, 5)).toBeNull();
  expect(sideways(-9, 7)).toBe(true); // 38 degrees: the library alone drops it
  expect(sideways(5, 12)).toBe(false);
});
