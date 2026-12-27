import type { IChartApi, Logical, Time } from "lightweight-charts";
import type { Hover } from "../../types";

// Spot is a place on the chart that outlives a redraw: a bar by its time, and
// a height within a pane.
export interface Spot {
  pane: number;
  time: Time;
  y: number; // px from the pane's top
}

// Crosshair moves the crosshair and reports where it is.
export interface Crosshair {
  at: () => Hover | null;
  // put picks a bar. The crosshair stays on it when the chart changes its size.
  put: (spot: Spot) => void;
  clear: () => void;
  // keep draws the chart again and puts the crosshair back on its bar.
  keep: (draw: () => void) => void;
  stop: () => void;
}

// hoverAt gives a place in a pane as one on the whole plot. Offsets are the
// layout's, so a turn of the chart does not change them.
function hoverAt(chart: IChartApi, pane: number, index: number, x: number, y: number) {
  const el = chart.panes()[pane]?.getHTMLElement();
  return el ? { index, x, y: el.offsetTop + y } : null;
}

// move puts the library's crosshair on a spot, or says null when its bar or
// pane is gone.
function move(chart: IChartApi, { pane, time, y }: Spot): Hover | null {
  const series = chart.panes()[pane]?.getSeries()[0];
  const price = series?.coordinateToPrice(y) ?? null;
  const index = chart.timeScale().timeToIndex(time, false);
  if (!series || price === null || index === null) return null;
  const x = chart.timeScale().logicalToCoordinate(index as unknown as Logical);
  if (x === null) return null;
  chart.setCrosshairPosition(price, time, series);
  return hoverAt(chart, pane, index, x, y);
}

export function followCrosshair(chart: IChartApi, onHover: (at: Hover | null) => void): Crosshair {
  let spot: Spot | null = null;
  let hover: Hover | null = null;
  let picked = false; // by put, not by where a mouse is
  let redrawing = false;
  let frame = 0; // the animation frame that ends the redrawing
  const report = (next: Spot | null, at: Hover | null) => {
    spot = at && next;
    if (at || hover) onHover(at);
    hover = at;
  };
  const place = (next: Spot) => {
    const at = move(chart, next);
    if (!at) chart.clearCrosshairPosition();
    report(next, at);
  };
  const cancel = () => {
    cancelAnimationFrame(frame);
    redrawing = false;
  };
  const keep = (draw: () => void) => {
    const kept = spot;
    cancel();
    if (!kept) return draw();
    redrawing = true;
    draw();
    // The library lays out in its next frame. draw asked for that one, so
    // this comes after it.
    frame = requestAnimationFrame(() => {
      redrawing = false;
      place(kept);
    });
  };
  chart.subscribeCrosshairMove(({ logical, time, point, paneIndex: pane, sourceEvent }) => {
    // A redraw reports a point that no pointer caused; keep has the last word.
    // A mouse that moves or leaves meanwhile ends the keep.
    const moved = point && !sourceEvent;
    if (redrawing && moved) return;
    // Another size leaves the crosshair on its pixel, not on its bar.
    if (picked && spot && moved) return keep(() => {});
    cancel();
    picked = false;
    // Beside the data there is an index, but no time.
    if (logical === undefined || time === undefined || !point || pane === undefined)
      return report(null, null);
    report({ pane, time, y: point.y }, hoverAt(chart, pane, logical, point.x, point.y));
  });
  return {
    at: () => hover,
    put(next) {
      cancel();
      picked = true;
      place(next);
    },
    clear() {
      cancel();
      if (!hover) return;
      chart.clearCrosshairPosition();
      report(null, null);
    },
    keep,
    stop: cancel,
  };
}
