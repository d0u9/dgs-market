import { expect, test } from "vitest";
import { placeByPointer, placeInCorner } from "./place";

const box = { width: 100, height: 80 };
const plot = { width: 600, height: 400 };

test("the box is beside the pointer and changes sides at an edge", () => {
  expect(placeByPointer({ x: 50, y: 50 }, box, plot)).toEqual({ left: 64, top: 64 });
  expect(placeByPointer({ x: 590, y: 390 }, box, plot)).toEqual({ left: 476, top: 296 });
  expect(placeByPointer({ x: 590, y: 50 }, box, plot)).toEqual({ left: 476, top: 64 });
});

test("the box stays on a plot with no room on either side", () => {
  expect(placeByPointer({ x: 60, y: 40 }, box, { width: 120, height: 90 })).toEqual({
    left: 0,
    top: 0,
  });
});

test("on a phone the box is in the corner away from the finger", () => {
  expect(placeInCorner({ x: 100 }, box, plot)).toEqual({ left: 494, top: 6 });
  expect(placeInCorner({ x: 400 }, box, plot)).toEqual({ left: 6, top: 6 });
});
