import { expect, it } from "vitest";
import { unturned } from "./turned";

// A box 300 wide and 100 high, turned clockwise, stands 100 wide and 300 high.
it("a point on a turned chart is read along the chart's own axes", () => {
  const box = { left: 20, top: 50, right: 120 };
  // The chart's own top left corner is the turned box's top right one.
  expect(unturned({ clientX: 120, clientY: 50 }, box)).toEqual({ clientX: 20, clientY: 50 });
  // Its bottom right corner is the turned box's bottom left one.
  expect(unturned({ clientX: 20, clientY: 350 }, box)).toEqual({ clientX: 320, clientY: 150 });
});
