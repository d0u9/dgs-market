import {
  CandlestickSeries,
  type CandlestickSeriesPartialOptions,
  CrosshairMode,
  createChart,
  HistogramSeries,
  type IChartApi,
  type ISeriesApi,
  LineSeries,
  LineStyle,
  type SeriesType,
  TickMarkType,
  type Time,
  type UTCTimestamp,
} from "lightweight-charts";
import { clockIn, dayIn } from "../../../market/time";
import type { ChartRenderer, ChartSpec, Pane, Series, Theme } from "../../types";
import { followCrosshair } from "./crosshair";
import { oneFinger } from "./finger";
import { insideLabels } from "./labels";
import { followFingers } from "./pinch";
import { keepSharp } from "./turned";
import { follow, type Shown } from "./window";

const toTime = (spec: ChartSpec, t: string): Time =>
  spec.intraday ? ((Date.parse(t) / 1000) as UTCTimestamp) : t;

// intradayLabels write the axis in the exchange's zone; the library itself
// knows only UTC. Daily bars are plain dates and need none.
function intradayLabels(spec: ChartSpec) {
  const at = (write: (ms: number) => string) => (t: Time) => write((t as number) * 1000);
  const hour = at(clockIn(spec.timeZone, spec.locale));
  const day = at(dayIn(spec.timeZone, spec.locale));
  return {
    tick: (t: Time, type: TickMarkType) => (type >= TickMarkType.Time ? hour(t) : day(t)),
    crosshair: (t: Time) => `${day(t)} ${hour(t)}`,
  };
}

function chartOptions(spec: ChartSpec, theme: Theme, inside: boolean) {
  // Both are always set: the library ignores an undefined option, so the last
  // intraday labels would stay and fail on a date. null asks for its own label.
  const labels = spec.intraday
    ? intradayLabels(spec)
    : { tick: () => null, crosshair: (t: Time) => String(t) };
  return {
    layout: {
      background: { color: "transparent" },
      textColor: theme("muted"),
      fontSize: 11,
      // The library's own mark needs an inline style, which the page's
      // policy refuses, and its link names this host. Chart shows one.
      attributionLogo: false,
      panes: { separatorColor: theme("grid") },
    },
    grid: { vertLines: { visible: false }, horzLines: { visible: !inside, color: theme("grid") } },
    rightPriceScale: { visible: !inside, borderColor: theme("grid") },
    timeScale: {
      borderColor: theme("grid"),
      minBarSpacing: 0.1,
      lockVisibleTimeRangeOnResize: true,
      timeVisible: spec.intraday,
      tickMarkFormatter: labels.tick,
    },
    crosshair: { mode: CrosshairMode.Normal },
    localization: {
      locale: spec.locale,
      dateFormat: "yyyy-MM-dd",
      timeFormatter: labels.crosshair,
    },
  };
}

function candleColors(theme: Theme): CandlestickSeriesPartialOptions {
  const [up, down] = [theme("rise"), theme("fall")];
  return {
    upColor: up,
    downColor: down,
    borderUpColor: up,
    borderDownColor: down,
    wickUpColor: up,
    wickDownColor: down,
  };
}

function addCandles(
  chart: IChartApi,
  s: Extract<Series, { kind: "candles" }>,
  times: readonly Time[],
  theme: Theme,
  opts: object,
  pane: number,
) {
  const api = chart.addSeries(CandlestickSeries, { ...opts, ...candleColors(theme) }, pane);
  api.setData(
    times.map((time, i) => {
      const b = s.bars[i];
      if (!b || b.open === null || b.high === null || b.low === null || b.close === null)
        return { time };
      const named = s.colors?.[i];
      const color = named && theme(named);
      const own = color ? { color, borderColor: color, wickColor: color } : {};
      return { time, open: b.open, high: b.high, low: b.low, close: b.close, ...own };
    }),
  );
  return api;
}

function addValues(
  chart: IChartApi,
  s: Exclude<Series, { kind: "candles" }>,
  times: readonly Time[],
  theme: Theme,
  opts: object,
  pane: number,
) {
  const api: ISeriesApi<"Line" | "Histogram"> =
    s.kind === "line"
      ? chart.addSeries(
          LineSeries,
          { ...opts, color: theme(s.color), lineWidth: s.width ?? 1 },
          pane,
        )
      : chart.addSeries(HistogramSeries, opts, pane);
  api.setData(
    times.map((time, i) => {
      const value = s.values[i] ?? null;
      if (value === null) return { time };
      const named = s.colors?.[i];
      return named ? { time, value, color: theme(named) } : { time, value };
    }),
  );
  return api;
}

function addPane(
  chart: IChartApi,
  pane: Pane,
  index: number,
  times: readonly Time[],
  theme: Theme,
  inside: boolean,
): ISeriesApi<SeriesType>[] {
  const added = pane.series.map((s, i) => {
    const opts = {
      priceLineVisible: i === 0 && index === 0,
      lastValueVisible: i === 0 && index === 0,
      priceFormat: { type: "custom" as const, formatter: pane.format, minMove: pane.step },
    };
    return s.kind === "candles"
      ? addCandles(chart, s, times, theme, opts, index)
      : addValues(chart, s, times, theme, opts, index);
  });
  const base = pane.base;
  const first = added[0];
  if (first && base !== undefined) addBase(first, base, theme);
  if (first && inside) first.attachPrimitive(insideLabels(first, pane, theme));
  chart.panes()[index]?.setStretchFactor(pane.share);
  return added;
}

// addBase draws the reference line and keeps it within the price scale.
function addBase(series: ISeriesApi<SeriesType>, base: number, theme: Theme) {
  series.createPriceLine({
    price: base,
    color: theme("muted"),
    lineWidth: 1,
    lineStyle: LineStyle.Dashed,
    axisLabelVisible: true,
  });
  series.applyOptions({
    autoscaleInfoProvider: (own: () => { priceRange: Range | null } | null) => {
      const info = own();
      const r = info?.priceRange;
      if (!r) return info;
      const priceRange = {
        minValue: Math.min(r.minValue, base),
        maxValue: Math.max(r.maxValue, base),
      };
      return { ...info, priceRange };
    },
  });
}
type Range = { minValue: number; maxValue: number };

export const renderer: ChartRenderer = {
  mount(el, onHover) {
    const chart = createChart(el, {
      autoSize: true,
      layout: { attributionLogo: false },
      handleScale: { pinch: false }, // followFingers does it
      handleScroll: { vertTouchDrag: false }, // a vertical swipe scrolls the page
    });
    const stopSharp = keepSharp(el);
    const stopPinch = followFingers(el, chart);
    const crosshair = followCrosshair(chart, onHover);
    const stopFinger = oneFinger(el, chart, crosshair);
    let drawn: ISeriesApi<SeriesType>[] = [];
    let shown: (Shown & { key: string }) | null = null;
    const draw = (spec: ChartSpec, theme: Theme, inside: boolean) => {
      const scale = chart.timeScale();
      const now = scale.getVisibleLogicalRange();
      for (const s of drawn) chart.removeSeries(s);
      chart.applyOptions(chartOptions(spec, theme, inside));
      const times = spec.times.map((t) => toTime(spec, t));
      drawn = spec.panes.flatMap((p, i) => addPane(chart, p, i, times, theme, inside));
      // Half a bar of room on each side keeps the outer candles whole.
      const { key, from, to } = spec.window;
      const next = { key, range: { from: from - 0.5, to: to + 0.5 }, last: times.length - 1 };
      const before = shown?.key === key ? shown : null;
      scale.setVisibleLogicalRange(now && before ? follow(now, before, next) : next.range);
      shown = next;
    };
    return {
      update(spec, theme, inside) {
        if (shown?.key !== spec.window.key) crosshair.clear(); // its bar is another one now
        crosshair.keep(() => draw(spec, theme, inside));
      },
      destroy() {
        stopSharp();
        stopPinch();
        stopFinger();
        crosshair.stop();
        chart.remove();
      },
    };
  },
};
