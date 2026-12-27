import type { Color, Pane } from "../chart/types";
import type { Bar } from "../market/model";
import type { Text } from "../text/en";
import type { Locale } from "../text/locale";

// Overlay names what the page's switches turn on.
export type Overlay = "ema5" | "ema26" | "ema120" | "histogram";
export type Overlays = Readonly<Record<Overlay, boolean>>;
export type Style = "candles" | "line";

// ViewInput is the same for every view: an instrument's bars, daily or
// weekly, and what the page's controls say.
export interface ViewInput {
  bars: readonly Bar[];
  style: Style;
  overlays: Overlays;
  locale: Locale;
}

// Reading is one value shown for a bar: the last one, or the one under the
// crosshair.
export interface Reading {
  label: string;
  value: string;
  color?: Color;
}

export interface Drawing {
  panes: Pane[];
  readings: (index: number) => Reading[];
}

// ViewDefinition is one way to look at an instrument. It computes from the
// bars and describes panes; it never fetches and knows no chart library.
export interface ViewDefinition {
  id: string; // in the page's address
  label: (text: Text) => string;
  defaults: Overlays;
  intraday: boolean; // whether 1D and 1W, a plain price line, make sense here
  draw: (input: ViewInput) => Drawing;
}
