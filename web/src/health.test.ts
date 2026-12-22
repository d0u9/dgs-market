import type { Copy, LinkState } from "@d0u9/keepsync";
import { expect, test } from "vitest";
import { healthOf, pageHealth } from "./health";

const copy = (c: Partial<Copy<number>>): Copy<number> => ({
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
const failed = { kind: "failed" } as const;
const good = copy({ value: 1, trusted: true });

test.each([
  ["loading", copy({}), link({ status: "connecting" })],
  ["disconnected", copy({}), link({ status: "retrying", failures: 1 })],
  ["good", good, link({})],
  ["disconnected", copy({ value: 1 }), link({ status: "connecting" })],
  ["failing", copy({ value: 1, problem: failed }), link({})],
  ["failing", copy({ problem: failed }), link({})],
  ["refused", copy({ value: 1 }), link({ status: "stopped" })],
])("%s", (want, c, l) => expect(healthOf(c, l)).toBe(want));

test("a page is as good as its quotes, unless the rest cannot be had", () => {
  const missing = copy({ problem: { kind: "missing" } });
  expect(pageHealth(good, [copy({}), missing], link({}))).toBe("good");
  expect(pageHealth(good, [copy({ problem: failed })], link({}))).toBe("failing");
  expect(pageHealth(copy({}), [good], link({}))).toBe("loading");
});
