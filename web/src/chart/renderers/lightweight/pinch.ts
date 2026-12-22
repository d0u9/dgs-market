import type { IChartApi } from "lightweight-charts";
import { watchTouches } from "../../touches";
import type { Range } from "./window";

// Fingers is where two fingers are: the middle between them, from the plot's
// left edge, and how far apart they are.
interface Fingers {
  x: number;
  apart: number;
}

// Pinch is what a pinch began with.
interface Pinch {
  middle: number; // the bar between the fingers, in the library's logical indexes
  bars: number; // bars per pixel
  apart: number;
}

const least = 10; // px; fingers closer than this would zoom without end

export function begin(range: Range, width: number, f: Fingers): Pinch {
  const bars = (range.to - range.from) / width;
  return { middle: range.from + f.x * bars, bars, apart: Math.max(least, f.apart) };
}

// pinched is the range that keeps the bar the pinch began on between the
// fingers, and zooms as much as they spread.
export function pinched(p: Pinch, width: number, f: Fingers): Range {
  const bars = (p.bars * p.apart) / Math.max(least, f.apart);
  const from = p.middle - f.x * bars;
  return { from, to: from + width * bars };
}

function fingers(e: TouchEvent): Fingers | null {
  const [a, b] = Array.from(e.touches);
  if (!a || !b || e.touches.length !== 2) return null;
  // Every pane begins at the plot's left edge. On a turned chart a touch is
  // given relative to the pane it is on.
  const { left } = (e.target as Element).getBoundingClientRect();
  return {
    x: (a.clientX + b.clientX) / 2 - left,
    apart: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY),
  };
}

// followFingers zooms the chart with two fingers. The library's own pinch
// keeps the middle it began with, zooms at half the fingers' pace, and does
// not start once one finger has moved. Returns what stops it.
export function followFingers(el: HTMLElement, chart: IChartApi): () => void {
  let pinch: Pinch | null = null;
  let swallow = false; // until every finger is up, or the last one would drag
  const scale = chart.timeScale();
  const down = (e: TouchEvent) => {
    pinch = null; // other fingers, another pinch
    if (e.touches.length === 1) swallow = false;
  };
  const move = (e: TouchEvent) => {
    // Begun here, not at touchstart: the second finger may be beside the chart.
    const f = fingers(e);
    if (f) swallow = true;
    if (!swallow) return;
    e.stopPropagation();
    if (e.cancelable) e.preventDefault();
    const range = scale.getVisibleLogicalRange();
    if (f && range) pinch ??= begin(range, scale.width(), f);
    if (f && pinch) scale.setVisibleLogicalRange(pinched(pinch, scale.width(), f));
  };
  const up = () => {
    pinch = null;
  };
  return watchTouches(el, {
    touchstart: down,
    touchmove: move,
    touchend: up,
    touchcancel: up,
  });
}
