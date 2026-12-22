import type { ChartSpec } from "../chart/types";
import { formatChange, formatPrice, formatVolume, priceStep } from "../market/format";
import { dayLine, rises, weekLine } from "../market/line";
import type { Bar, Line, Quote } from "../market/model";
import { pct } from "../market/quote";
import { type Range, rangeStart } from "../market/range";
import { moment } from "../market/time";
import { weeklyBars, weekOf } from "../market/weekly";
import { fill, type Locale } from "../text/locale";
import type { Overlays, Reading, Style, ViewDefinition } from "../views/types";

export type Intraday = "1D" | "1W";
export const isIntraday = (r: Range): r is Intraday => r === "1D" || r === "1W";

// Picture is a chart with the text for each of its times.
export interface Picture {
  spec: ChartSpec;
  title: (index: number) => string;
  readings: (index: number) => Reading[];
}

// intradayPicture is an instrument's small chart in full size: the trading day,
// or the last seven days.
export function intradayPicture(ins: Quote, line: Line, range: Intraday, locale: Locale): Picture {
  const { text } = locale;
  const drawn = range === "1D" ? dayLine(line, ins) : weekLine(line, ins);
  const { points, base } = drawn;
  const times = points.map(([t]) => t);
  const values = points.map(([, v]) => v);
  const color = rises(drawn) ? "rise" : "fall";
  return {
    spec: {
      times,
      intraday: true,
      timeZone: ins.timezone,
      locale: locale.tag,
      panes: [
        {
          share: 1,
          series: [{ kind: "line", values, color, width: 2 }],
          format: (v) => formatPrice(v, locale.tag),
          step: priceStep(values),
          base: base ?? undefined,
        },
      ],
      window: { key: `${ins.id}/${range}`, from: 0, to: times.length - 1 },
    },
    title: (i) => moment(times[i] ?? "", ins.timezone, locale.tag),
    readings: (i) => {
      const v = values[i] ?? null;
      return [
        { label: text.market.last, value: formatPrice(v, locale.tag) },
        { label: text.market.change, value: formatChange(pct(v, base), false, locale.tag) },
      ];
    },
  };
}

function barReadings(bars: readonly Bar[], i: number, locale: Locale): Reading[] {
  const { text } = locale;
  const b = bars[i];
  if (!b) return [];
  const price = (v: number | null) => formatPrice(v, locale.tag);
  const change = pct(b.close, bars[i - 1]?.close ?? null);
  return [
    ...(b.open === null ? [] : [{ label: text.market.o, value: price(b.open) }]),
    { label: text.market.h, value: price(b.high) },
    { label: text.market.l, value: price(b.low) },
    { label: text.market.c, value: price(b.close) },
    { label: text.market.change, value: formatChange(change, false, locale.tag) },
    ...(b.volume === null
      ? []
      : [{ label: text.market.v, value: formatVolume(b.volume, locale.tag) }]),
  ];
}

interface BarsOptions {
  ins: Quote;
  days: readonly Bar[]; // with the day in progress, at least one
  range: Exclude<Range, Intraday>;
  weekly: boolean;
  view: ViewDefinition;
  style: Style;
  overlays: Overlays;
  locale: Locale;
}

// barsPicture is a view over daily or weekly bars. Every bar is drawn and
// computed from; the range only says which part is shown first.
export function barsPicture(o: BarsOptions): Picture {
  const { ins, days, range, weekly, view, style, overlays, locale } = o;
  const bars = weekly ? weeklyBars(days) : days;
  const drawing = view.draw({ bars, style, overlays, locale });
  const start = rangeStart(days.at(-1)?.day ?? "", range);
  const first = start && weekly ? weekOf(start) : start;
  const from = first === null ? 0 : bars.findIndex((b) => b.day >= first);
  return {
    spec: {
      times: bars.map((b) => b.day),
      intraday: false,
      timeZone: ins.timezone,
      locale: locale.tag,
      panes: drawing.panes,
      window: { key: `${ins.id}/${range}/${weekly}`, from, to: bars.length - 1 },
    },
    title: (i) => {
      const day = bars[i]?.day ?? "";
      return weekly ? fill(locale.text.market.weekOf, { date: day }) : day;
    },
    readings: (i) => [...barReadings(bars, i, locale), ...drawing.readings(i)],
  };
}
