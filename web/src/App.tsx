import type { KeepSync } from "@d0u9/keepsync";
import { useCopy, useLink } from "@d0u9/keepsync/react";
import { useMemo, useRef } from "react";
import { pageHealth } from "./health";
import { useLocale } from "./language";
import { bars, lines, quotes } from "./market/model";
import { useNow } from "./now";
import { Boundary } from "./pages/Boundary";
import { InstrumentPage } from "./pages/InstrumentPage";
import { ListPage } from "./pages/ListPage";
import { useSwaps } from "./pages/swaps";
import { usePhone } from "./phone";
import { useRoute } from "./route";

interface Props {
  sync: KeepSync;
}

// App opens the page the address names. What the user swapped and how far the
// list is scrolled outlive a page.
export function App({ sync }: Props) {
  const [locale, onLocale] = useLocale();
  const route = useRoute();
  const phone = usePhone();
  const shared = { sync, locale, onLocale, phone, now: useNow(), swaps: useSwaps() };
  const place = useRef(0);
  return (
    <main className={phone ? "phone" : undefined}>
      <Boundary key={route.page === "list" ? "" : route.id} text={locale.text}>
        {route.page === "list" ? (
          <List {...shared} place={place} />
        ) : (
          <Instrument {...shared} id={route.id} view={route.view} />
        )}
      </Boundary>
    </main>
  );
}

type Shared = Omit<Parameters<typeof ListPage>[0], "quotes" | "lines" | "health" | "place"> & Props;

function List({ sync, ...props }: Shared & Pick<Parameters<typeof ListPage>[0], "place">) {
  const copies = { quotes: useCopy(sync, quotes), lines: useCopy(sync, lines) };
  const health = pageHealth(copies.quotes, [copies.lines], useLink(sync));
  return <ListPage {...props} {...copies} health={health} />;
}

function Instrument({ sync, id, ...props }: Shared & { id: string; view: string | null }) {
  const history = useMemo(() => bars(id), [id]);
  const copies = {
    quotes: useCopy(sync, quotes),
    lines: useCopy(sync, lines),
    bars: useCopy(sync, history),
  };
  const health = pageHealth(copies.quotes, [copies.lines, copies.bars], useLink(sync));
  return <InstrumentPage {...props} {...copies} id={id} health={health} />;
}
