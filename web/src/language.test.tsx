import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, expect, test, vi } from "vitest";
import { useLocale } from "./language";

function Shown() {
  const [locale] = useLocale();
  return locale.tag;
}

function open(browser: string, getItem: () => string | null) {
  vi.stubGlobal("navigator", { language: browser });
  vi.stubGlobal("localStorage", { getItem });
  return renderToStaticMarkup(<Shown />);
}

afterEach(() => vi.unstubAllGlobals());

test("the language picked before wins over the browser's", () => {
  expect(open("en-AU", () => "zh-CN")).toBe("zh-CN");
  expect(open("zh-CN", () => null)).toBe("zh-CN");
});

test("a browser that refuses storage gets its own language", () => {
  const refuse = () => {
    throw new Error("refused");
  };
  expect(open("zh-CN", refuse)).toBe("zh-CN");
});
