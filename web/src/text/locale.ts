import { en, type Text } from "./en";
import { zhCN } from "./zh-CN";

export interface Locale {
  tag: string; // for Intl and the page's lang
  text: Text;
}

const english: Locale = { tag: "en", text: en };

// The only list of languages.
export const locales: readonly Locale[] = [english, { tag: "zh-CN", text: zhCN }];

const languageOf = (tag: string) => tag.toLowerCase().split("-")[0];

// localeFor picks the catalog for a language, whatever its region; English for
// one that has none.
export function localeFor(language: string): Locale {
  return locales.find((l) => languageOf(l.tag) === languageOf(language)) ?? english;
}

// nextLocale is the language after this one.
export function nextLocale(locale: Locale): Locale {
  return locales[(locales.indexOf(locale) + 1) % locales.length] ?? english;
}

// fill replaces each {name} in template with params[name].
export function fill(template: string, params: Readonly<Record<string, string>>): string {
  return template.replace(/\{(\w+)\}/g, (m, k: string) => params[k] ?? m);
}
