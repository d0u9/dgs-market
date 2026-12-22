import type { Copy, LinkState } from "@d0u9/keepsync";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import demo from "../../examples/demo/quotes.json";
import { healthOf } from "./health";
import type { Items, Quote } from "./market/model";
import { QuoteList } from "./QuoteList";
import { localeFor } from "./text/locale";
import { zhCN } from "./text/zh-CN";

const value: Items<Quote> = {
  items: (demo.items as Omit<Quote, "stale">[]).map((q) => ({ ...q, stale: false })),
};
const copy = (c: Partial<Copy<Items<Quote>>>): Copy<Items<Quote>> => ({
  value: undefined,
  trusted: false,
  problem: null,
  unconfirmedSince: null,
  ...c,
});
const link = (l: Partial<LinkState>): LinkState => ({
  status: "open",
  who: undefined,
  problem: null,
  failures: 0,
  lastMessageAt: null,
  settingsError: null,
  ...l,
});
const html = (c: Copy<Items<Quote>>, language = "en") =>
  renderToStaticMarkup(<QuoteList copy={c} link={link({})} locale={localeFor(language)} />);

describe("healthOf", () => {
  const failed = { kind: "failed" } as const;
  test.each([
    ["loading", copy({}), link({ status: "connecting" })],
    ["disconnected", copy({}), link({ status: "retrying", failures: 1 })],
    ["good", copy({ value, trusted: true }), link({})],
    ["disconnected", copy({ value }), link({ status: "connecting" })],
    ["failing", copy({ value, problem: failed }), link({})],
    ["failing", copy({ problem: failed }), link({})],
    ["refused", copy({ value }), link({ status: "stopped" })],
  ])("%s", (want, c, l) => expect(healthOf(c, l)).toBe(want));
});

test("shows prices with their currency and the exchange's time", () => {
  const out = html(copy({ value, trusted: true }));
  expect(out).toContain("AAA Index");
  expect(out).toContain("2026-01-05 16:00");
  expect(out).toMatch(/<span class="price">[\d.]+<small>USD<\/small>/);
  expect(out).not.toContain("untrusted");
  expect(out).not.toContain("Not updating");
});

test("keeps the last prices, marked, when they are not trusted", () => {
  const out = html(copy({ value }));
  expect(out).toContain("untrusted");
  expect(out).toContain("Disconnected");
  expect(out).toContain("AAA Index");
});

test("marks the one instrument that does not update, and one without a price", () => {
  const [a, b, ...rest] = value.items as [Quote, Quote];
  const items = [{ ...a, stale: true }, { ...b, price: null, as_of: null }, ...rest];
  const out = html(copy({ value: { items }, trusted: true }));
  expect(out.match(/Not updating/g)).toHaveLength(1);
  expect(out.match(/No price yet/g)).toHaveLength(1);
});

test("speaks the browser's language", () => {
  expect(html(copy({ value }), "zh-TW")).toContain(zhCN.title);
  expect(html(copy({ value }), "fr")).toContain("Markets");
});
