import { expect, test } from "vitest";
import { fill, localeFor, locales, nextLocale } from "./locale";

test("a language has its catalog whatever the region, or English", () => {
  expect(["zh", "zh-TW", "ZH-cn", "en-AU", "fr", ""].map((l) => localeFor(l).tag)).toEqual([
    "zh-CN",
    "zh-CN",
    "zh-CN",
    "en",
    "en",
    "en",
  ]);
});

test("the switch goes through every language and back", () => {
  const start = localeFor("en");
  const seen = [start];
  for (let l = nextLocale(start); l !== start; l = nextLocale(l)) seen.push(l);
  expect(seen).toEqual(locales);
});

test("fill keeps a name it does not know", () => {
  expect(fill("{a} {b}", { a: "1" })).toBe("1 {b}");
});
