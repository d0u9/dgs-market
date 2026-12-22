import { expect, it, test } from "vitest";
import type { Bar } from "../market/model";
import { localeFor } from "../text/locale";
import { viewFor, views } from "./registry";

const bars = Array.from({ length: 200 }, (_, i): Bar => {
  const close = 100 + 9 * Math.sin(i / 9);
  const day = new Date(Date.UTC(2029, 0, 1 + i)).toISOString().slice(0, 10);
  return { day, open: close - 1, high: close + 1, low: close - 2, close, volume: 5 };
});
const on = { ema5: true, ema26: true, ema120: true, histogram: true };

it.each(views.map((v) => [v.id, v] as const))("%s has one value for each bar", (_, view) => {
  for (const overlays of [view.defaults, on]) {
    const drawing = view.draw({ bars, style: "candles", overlays, locale: localeFor("en") });
    for (const s of drawing.panes.flatMap((p) => p.series)) {
      expect(s.kind === "candles" ? s.bars : s.values).toHaveLength(bars.length);
      if (s.colors) expect(s.colors).toHaveLength(bars.length);
    }
    const labels = drawing.readings(bars.length - 1).map((r) => r.label);
    expect(new Set(labels).size).toBe(labels.length);
  }
});

test("an address that names no view opens the default", () => {
  expect(viewFor("elder").id).toBe("elder");
  expect(viewFor("other")).toBe(views[0]);
  expect(viewFor(null)).toBe(views[0]);
});

test("volume takes a direction's colour only when it is known", () => {
  const bar = { day: "2030-01-02", open: 2, high: 4, low: 1, close: 3, volume: 5 };
  const input = { style: "candles", overlays: views[0].defaults, locale: localeFor("en") } as const;
  const days = [bar, { ...bar, close: 1 }, { ...bar, open: null }];
  const volume = viewFor("price").draw({ ...input, bars: days }).panes[1]?.series[0];
  expect(volume?.colors).toEqual(["rise", "fall", "muted"]);
});
