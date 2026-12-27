import type { IChartApi, MouseEventParams } from "lightweight-charts";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { Hover } from "../../types";
import { followCrosshair } from "./crosshair";

// A chart with two panes, 10px for each bar, and a day for each bar.
function fakeChart(days: string[]) {
  let moved: (p: MouseEventParams) => void = () => {};
  const pane = (offsetTop: number) => ({
    getHTMLElement: () => ({ offsetTop }),
    getSeries: () => [{ coordinateToPrice: (y: number) => y }],
  });
  const chart = {
    panes: () => [pane(0), pane(300)],
    timeScale: () => ({
      timeToIndex: (t: string) => (days.includes(t) ? days.indexOf(t) : null),
      logicalToCoordinate: (i: number) => i * 10,
    }),
    setCrosshairPosition: vi.fn(),
    clearCrosshairPosition: vi.fn(),
    subscribeCrosshairMove: (f: typeof moved) => {
      moved = f;
    },
  };
  return {
    chart: chart as unknown as IChartApi,
    move: (p: object) => moved(p as MouseEventParams),
  };
}

const frames: (() => void)[] = [];
beforeEach(() => {
  frames.length = 0;
  vi.stubGlobal("requestAnimationFrame", (f: () => void) => frames.push(f));
  vi.stubGlobal("cancelAnimationFrame", (n: number) => {
    frames[n - 1] = () => {};
  });
});
afterEach(() => vi.unstubAllGlobals());

const mouse = { logical: 2, time: "2026-01-03", point: { x: 21, y: 5 }, paneIndex: 1 };

function followed() {
  const days = ["2026-01-01", "2026-01-02", "2026-01-03"];
  const { chart, move } = fakeChart(days);
  const seen: (Hover | null)[] = [];
  return { days, move, seen, crosshair: followCrosshair(chart, (at) => seen.push(at)) };
}

test("reports a place on the whole plot, and nothing beside the data", () => {
  const { move, seen } = followed();
  move(mouse);
  move({ logical: 7, point: { x: 70, y: 5 }, paneIndex: 1 });
  expect(seen).toEqual([{ index: 2, x: 21, y: 305 }, null]);
});

test("stays on its bar while the chart is drawn again", () => {
  const { days, move, seen, crosshair } = followed();
  move(mouse);
  crosshair.keep(() => {
    expect(frames).toHaveLength(0); // the library asks for its frame first
    move({ ...mouse, logical: 1, time: "2026-01-02" }); // the redraw moves the crosshair
    days.shift(); // the oldest bar has gone
  });
  for (const f of frames) f();
  expect(seen).toEqual([
    { index: 2, x: 21, y: 305 },
    { index: 1, x: 10, y: 305 },
  ]);
});

test("follows a mouse that leaves or moves before the redraw is laid out", () => {
  const left = followed();
  left.move(mouse);
  left.crosshair.keep(() => {});
  left.move({});
  for (const f of frames) f();
  expect(left.seen.at(-1)).toBeNull();

  frames.length = 0;
  const moved = followed();
  moved.move(mouse);
  moved.crosshair.keep(() => {});
  moved.move({ ...mouse, logical: 0, time: "2026-01-01", sourceEvent: {} });
  for (const f of frames) f();
  expect(moved.seen.at(-1)?.index).toBe(0);
});

test("a bar that was picked stays picked when the chart changes its size", () => {
  // The library leaves the crosshair on its pixel, now another bar's.
  const resized = { ...mouse, logical: 0, time: "2026-01-01" };
  const { move, seen, crosshair } = followed();
  crosshair.put({ pane: 1, time: "2026-01-03", y: 5 });
  move(resized);
  for (const f of frames) f();
  expect(seen.map((at) => at?.index)).toEqual([2, 2]);

  // Under a mouse the bar is the one where the mouse is.
  move({ ...mouse, sourceEvent: {} });
  move(resized);
  expect(seen.at(-1)?.index).toBe(0);
});

test("goes when its bar is gone, or when it is cleared before the redraw", () => {
  const gone = followed();
  gone.move(mouse);
  gone.crosshair.keep(() => {});
  gone.days.pop();
  for (const f of frames) f();
  expect(gone.seen.at(-1)).toBeNull();

  frames.length = 0;
  const cleared = followed();
  cleared.move(mouse);
  cleared.crosshair.keep(() => {});
  cleared.crosshair.clear();
  for (const f of frames) f();
  expect(cleared.seen.at(-1)).toBeNull();
});
