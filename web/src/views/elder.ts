import type { Color } from "../chart/types";
import { unknown } from "../market/format";
import { ema, type Impulse, impulse, macd } from "../market/indicators";
import { closes, emaLabel, macdPane, pricePane } from "./parts";
import type { ViewDefinition } from "./types";

const colorOf: Record<Impulse, Color> = { bullish: "rise", bearish: "fall", neutral: "neutral" };

const n = 13; // days of the trend, as the method defines it

// elder shows the Elder Impulse: each bar coloured by whether the trend
// (EMA 13) and the momentum (MACD histogram) agree.
export const elder: ViewDefinition = {
  id: "elder",
  label: (text) => text.chart.elder,
  defaults: { ema5: false, ema26: false, ema120: false, histogram: true },
  intraday: false,
  draw(input) {
    const { locale, bars, overlays } = input;
    const trend = ema(closes(bars), n);
    const m = macd(closes(bars));
    const states = impulse(trend, m.histogram);
    const colors = states.map((s): Color => (s ? colorOf[s] : "muted"));
    const main = pricePane(input, colors, [
      { label: emaLabel(n, locale.text), color: "ema13", values: trend },
    ]);
    const momentum = macdPane(m, colors, { histogram: overlays.histogram, lines: true }, input);
    return {
      panes: [main.pane, momentum.pane],
      readings: (i) => {
        const s = states[i];
        const state = s
          ? { label: locale.text.chart.impulse, value: locale.text.chart[s], color: colorOf[s] }
          : { label: locale.text.chart.impulse, value: unknown };
        return [state, ...main.readings(i), ...momentum.readings(i)];
      },
    };
  },
};
