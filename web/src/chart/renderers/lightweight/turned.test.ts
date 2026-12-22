import { expect, it } from "vitest";
import { sizeUnturned } from "./turned";

it("a turned canvas is sized by its layout, an upright one by its box", () => {
  const layout = { width: 812, height: 40 };
  expect(sizeUnturned({ width: 40, height: 812 }, layout)).toEqual(layout);
  expect(sizeUnturned({ width: 811.5, height: 40 }, layout)).toBeNull();
});
