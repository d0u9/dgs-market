import type { Health } from "../health";

export const en = {
  title: "Markets",
  noPrice: "No price yet",
  stale: "Not updating",
  health: {
    good: "",
    loading: "Loading…",
    disconnected: "Disconnected. Trying again.",
    refused: "The server refused this page.",
    failing: "The data source does not answer. Trying again.",
  } satisfies Record<Health, string>,
  chart: {
    price: "Price",
    elder: "Elder Impulse",
    impulse: "Impulse",
    bullish: "Bullish",
    bearish: "Bearish",
    neutral: "Neutral",
    ema: "EMA{n}",
    macd: "MACD",
    signal: "Signal",
    histogram: "Histogram",
    failed: "The chart could not be loaded",
    by: "Chart by TradingView",
  },
};

export type Text = typeof en;
