import { en, type Text } from "./en";
import { zhCN } from "./zh-CN";

export interface Locale {
  tag: string; // for Intl and the page's lang
  text: Text;
}

// localeFor picks the catalog for the browser's language.
export function localeFor(language: string): Locale {
  return language.toLowerCase().startsWith("zh")
    ? { tag: "zh-CN", text: zhCN }
    : { tag: "en", text: en };
}
