import type { Copy } from "@d0u9/keepsync";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import demoBars from "../../../examples/demo/bars/aaa.json";
import demoLines from "../../../examples/demo/lines.json";
import demoQuotes from "../../../examples/demo/quotes.json";
import type { Health } from "../health";
import type { Bars, Items, Line, Quote } from "../market/model";
import { localeFor } from "../text/locale";
import { zhCN } from "../text/zh-CN";
import { InstrumentPage } from "./InstrumentPage";
import { ListPage } from "./ListPage";

// The demo's files, which the server's own types decode, as the server sends
// them.
const items = (demoQuotes.items as Omit<Quote, "stale">[]).map((q) => ({ ...q, stale: false }));
const [aaa, bbb, pair] = items as [Quote, Quote, Quote];
const lines = {
  items: (demoLines.items as unknown as Omit<Line, "stale">[]).map((l) => ({ ...l, stale: false })),
};
const bars: Bars = { ...demoBars, stale: false };

const none = { value: undefined, trusted: false, problem: null, unconfirmedSince: null };
const good = <T,>(value: T): Copy<T> => ({ ...none, value, trusted: true });
const missing: Copy<Bars> = { ...none, problem: { kind: "missing" } };
const now = Date.parse("2026-01-05T15:00:00Z"); // while AAA trades
const shared = {
  now,
  phone: false,
  swaps: { has: () => false, toggle: () => {} },
  onLocale: () => {},
};

interface ListOptions {
  quotes?: Copy<Items<Quote>>;
  lines?: Copy<Items<Line>>;
  health?: Health;
  phone?: boolean;
  swapped?: boolean;
  language?: string;
}
const list = ({ language = "en", swapped = false, ...o }: ListOptions = {}) =>
  renderToStaticMarkup(
    <ListPage
      {...shared}
      quotes={good({ items })}
      lines={good(lines)}
      health="good"
      place={{ current: 0 }}
      {...o}
      swaps={{ has: () => swapped, toggle: () => {} }}
      locale={localeFor(language)}
    />,
  );
const instrument = (o: Partial<Parameters<typeof InstrumentPage>[0]> = {}) =>
  renderToStaticMarkup(
    <InstrumentPage
      {...shared}
      id="aaa"
      view={null}
      quotes={good({ items })}
      lines={good(lines)}
      bars={good(bars)}
      health="good"
      locale={localeFor("en")}
      {...o}
    />,
  );
const ids = (html: string) => Array.from(html.matchAll(/#\/([a-z-]+)"/g), (m) => m[1]);

describe("the list", () => {
  test("has every instrument, by group; a phone shows the rates first", () => {
    expect(ids(list())).toEqual(["aaa", "bbb", "aaa-bbb"]);
    expect(ids(list({ phone: true }))).toEqual(["aaa-bbb", "aaa", "bbb"]);
    expect(list()).toContain("6,083");
    expect(list().match(/<path d=/g)).toHaveLength(3);
  });

  test("shows prices before the lines have come", () => {
    const html = list({ lines: none });
    expect(html).toContain("6,083");
    expect(html).not.toContain("<path");
  });

  test("keeps the last prices, marked, when they are not trusted", () => {
    const html = list({ health: "disconnected" });
    expect(html).toContain("untrusted");
    expect(html).toContain('class="health alarm">Disconnected');
    expect(list({ health: "loading" })).not.toContain("alarm");
    expect(list({})).not.toContain("alarm");
    expect(html).toContain("6,083");
  });

  test("marks the one that does not update, and shows one with nothing known", () => {
    const blank = Object.fromEntries(
      Object.entries(bbb).map(([k, v]) => [k, typeof v === "number" ? null : v]),
    ) as unknown as Quote;
    const quotes = good({
      items: [
        { ...aaa, stale: true },
        { ...blank, as_of: null, session: null },
      ],
    });
    for (const phone of [false, true]) {
      const html = list({ quotes, phone });
      expect(html.match(/Not updating/g)).toHaveLength(1);
      expect(ids(html)).toEqual(["aaa", "bbb"]);
      expect(html).not.toMatch(/NaN|null|undefined/);
    }
  });

  test("a swapped pair takes its price, line and name round", () => {
    const html = list({ quotes: good({ items: [pair] }), swapped: true });
    expect(html).toContain("BBB/AAA");
    expect(html).toContain("0.65755");
    expect(html).toContain("spark down");
  });

  test("is in one language and offers the other", () => {
    expect(list({ language: "zh-CN" })).toContain(zhCN.title);
    expect(list({ language: "zh-CN" })).toContain(">English</button>");
    expect(list()).toMatch(/lang="zh-CN">\p{Script=Han}+<\/button>/u);
    expect(instrument()).toContain('lang="zh-CN"');
  });
});

describe("an instrument's page", () => {
  test("shows its figures, and reads the last bar, the day in progress", () => {
    const html = instrument();
    expect(html).toContain("AAA Index");
    expect(html).toContain("2026-01-05");
    expect(html).toContain("unfinished");
    expect(html).toContain('href="#/aaa/elder"');
  });

  test("says that it loads, or that there is no such instrument", () => {
    expect(instrument({ bars: none })).toContain("Loading");
    expect(instrument({ id: "ccc" })).toContain("no instrument ccc");
    expect(instrument({ id: "ccc", quotes: none, health: "loading" })).not.toContain("ccc");
  });

  test("without a history the day's line is left", () => {
    const html = instrument({ bars: missing });
    expect(html).toContain("lib-chart");
    expect(html).not.toContain(">1Y<");
  });

  test("links to the source's own page, where there is one", () => {
    expect(instrument()).toContain('href="https://quotes.example.test/AAA"');
    expect(instrument({ id: "bbb" })).not.toContain("elsewhere");
  });

  test("marks a history that is old", () => {
    expect(instrument({ bars: good({ ...bars, stale: true }) })).toContain("Not updating");
  });
});
