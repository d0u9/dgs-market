import type { KeepSync } from "@d0u9/keepsync";
import { useCopy, useLink } from "@d0u9/keepsync/react";
import { quotes } from "./market/model";
import { QuoteList } from "./QuoteList";
import type { Locale } from "./text/locale";

// App follows the quotes and hands the page its copy.
export function App({ sync, locale }: { sync: KeepSync; locale: Locale }) {
  return <QuoteList copy={useCopy(sync, quotes)} link={useLink(sync)} locale={locale} />;
}
