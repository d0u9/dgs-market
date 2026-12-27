import type { Hover } from "../chart/types";

interface Size {
  width: number;
  height: number;
}

const beside = 14; // px between the pointer and the box
const margin = 6; // px between a box in a corner and the plot's edge

// placeByPointer puts a box to the lower right of the pointer, and on the
// other side where it would leave the plot.
export function placeByPointer(at: Pick<Hover, "x" | "y">, box: Size, plot: Size) {
  const side = (p: number, size: number, room: number) =>
    p + beside + size <= room ? p + beside : Math.max(0, p - beside - size);
  return { left: side(at.x, box.width, plot.width), top: side(at.y, box.height, plot.height) };
}

// placeInCorner puts a box in the upper corner away from the finger, which
// would cover a box beside it.
export function placeInCorner(at: Pick<Hover, "x">, box: Size, plot: Size) {
  const left = at.x < plot.width / 2 ? plot.width - box.width - margin : margin;
  return { left, top: margin };
}
