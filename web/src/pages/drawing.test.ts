import { expect, it, test } from "vitest";
import type { Bar, Line, Quote } from "../market/model";
import { localeFor } from "../text/locale";
import { views } from "../views/registry";
import { barsPicture, intradayPicture } from "./drawing";

const locale = localeFor("en");
const ins = {
  id: "aaa",
  timezone: "America/New_York",
  price: 12,
  previous_close: 10,
  as_of: "2030-01-04T14:35:00Z",
} as Quote;
const line: Line = {
  id: "aaa",
  day: { base: 10, points: [["2030-01-04T14:30:00Z", 11]] },
  week: [["2030-01-02T14:30:00Z", 16]],
  stale: false,
};

const dates = Array.from({ length: 400 }, (_, i) =>
  new Date(Date.UTC(2029, 0, 1 + i)).toISOString().slice(0, 10),
);
const days = dates.map((day, i): Bar => {
  const close = 100 + 9 * Math.sin(i / 9);
  return { day, open: close - 1, high: close + 1, low: close - 2, close, volume: 5 };
});
const on = { ema5: true, ema26: true, ema120: true, histogram: true };
const options = { ins, days, range: "1M", weekly: false, style: "candles", locale } as const;

it.each(views.map((v) => [v.id, v] as const))("%s keeps one value per time", (_, view) => {
  for (const weekly of [false, true]) {
    for (const overlays of [view.defaults, on]) {
      const { spec, readings } = barsPicture({ ...options, weekly, view, overlays });
      for (const s of spec.panes.flatMap((p) => p.series)) {
        expect(s.kind === "candles" ? s.bars : s.values).toHaveLength(spec.times.length);
        if (s.colors) expect(s.colors).toHaveLength(spec.times.length);
      }
      const labels = readings(spec.times.length - 1).map((r) => r.label);
      expect(new Set(labels).size).toBe(labels.length);
    }
  }
});

test("a range moves the window, not the data", () => {
  const view = views[0];
  const month = barsPicture({ ...options, view, overlays: view.defaults }).spec;
  expect(month.times).toHaveLength(400);
  expect(month.times[month.window.from]).toBe("2030-01-04");
  const all = barsPicture({ ...options, range: "All", view, overlays: view.defaults }).spec;
  expect(all.window).toMatchObject({ from: 0, to: 399 });
});

test("the day compares with the previous close, the week with its first price", () => {
  const day = intradayPicture(ins, line, "1D", locale);
  expect(day.spec.panes[0]?.base).toBe(10);
  expect(day.title(0)).toBe("2030-01-04 09:30");
  expect(day.readings(1).map((r) => r.value)).toEqual(["12.000", "+20.0%"]);
  const week = intradayPicture(ins, line, "1W", locale).spec.panes[0];
  expect(week?.base).toBe(16);
  expect(week?.series[0]).toMatchObject({ color: "fall" });
});
