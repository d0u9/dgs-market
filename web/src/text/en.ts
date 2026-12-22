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
};

export type Text = typeof en;
