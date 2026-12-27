import type { Values } from "../market/indicators";
import type { Bar } from "../market/model";

// The chart's own description of a drawing. Views produce it; only a
// renderer knows the library that draws it.

// Color names a CSS variable, --chart-<name>.
export type Color =
  | "rise"
  | "fall"
  | "neutral"
  | "text"
  | "muted"
  | "grid"
  | "ema5"
  | "ema13"
  | "ema26"
  | "ema120"
  | "signal";

// Series hold one value per time of the spec; null is a gap. colors, where
// given, colour each value.
export type Series =
  | { kind: "candles"; bars: readonly Bar[]; colors?: readonly Color[] }
  | { kind: "line"; values: Values; color: Color; colors?: readonly Color[]; width?: 1 | 2 }
  | { kind: "histogram"; values: Values; colors: readonly Color[] };

// Pane is one plot; panes are stacked and share the time axis.
export interface Pane {
  share: number; // height relative to the other panes
  series: readonly Series[]; // the first one carries the last-value label
  format: (v: number) => string;
  step: number; // the smallest difference the axis shows
  base?: number; // a dashed reference line, such as the previous close
}

export interface ChartSpec {
  times: readonly string[]; // dates, or instants when intraday
  intraday: boolean;
  timeZone: string; // of intraday labels
  locale: string;
  panes: readonly Pane[];
  // window is the part first shown, in indexes of times. It applies until the
  // user moves the chart, and again when key changes.
  window: { key: string; from: number; to: number };
}

export type Theme = (color: Color | "card") => string;

export interface ChartHandle {
  // inside writes the price labels on the plot instead of beside it.
  update: (spec: ChartSpec, theme: Theme, inside: boolean) => void;
  destroy: () => void;
}

// Hover is the bar under the crosshair, and where on the plot the crosshair
// is: px from the top left corner, before any turn of the chart.
export interface Hover {
  index: number;
  x: number;
  y: number;
}

// ChartRenderer is what a chart library's adapter provides. onHover gets null
// when the crosshair is on no bar.
export interface ChartRenderer {
  mount: (el: HTMLElement, onHover: (at: Hover | null) => void) => ChartHandle;
}
