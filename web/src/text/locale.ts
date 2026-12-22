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

// fill replaces each {name} in template with params[name].
export function fill(template: string, params: Readonly<Record<string, string>>): string {
  return template.replace(/\{(\w+)\}/g, (m, k: string) => params[k] ?? m);
}
