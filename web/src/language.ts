import { useLayoutEffect, useState } from "react";
import { type Locale, localeFor } from "./text/locale";

const key = "language";

// A browser may refuse storage. The choice then lasts as long as the page.
function stored(): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function store(tag: string) {
  try {
    localStorage.setItem(key, tag);
  } catch {
    // see stored
  }
}

// useLocale is the language the user picked, else the browser's, and what picks
// another. The document says which one it is in.
export function useLocale(): [Locale, (l: Locale) => void] {
  const [locale, setLocale] = useState(() => localeFor(stored() ?? navigator.language));
  useLayoutEffect(() => {
    document.documentElement.lang = locale.tag;
    document.title = locale.text.title;
  }, [locale]);
  const pick = (l: Locale) => {
    store(l.tag);
    setLocale(l);
  };
  return [locale, pick];
}
