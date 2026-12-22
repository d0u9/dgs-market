import { useMemo, useState } from "react";
import type { Quote } from "../market/model";
import { invert, pairLabel } from "../market/quote";
import type { Locale } from "../text/locale";

// Swaps are the currency pairs shown the other way round, shared by the list
// and the instruments' pages.
export interface Swaps {
  has: (id: string) => boolean;
  toggle: (id: string) => void;
}

export function useSwaps(): Swaps {
  const [ids, setIds] = useState<ReadonlySet<string>>(new Set());
  return useMemo(
    () => ({
      has: (id) => ids.has(id),
      toggle: (id) =>
        setIds((s) => (s.has(id) ? new Set([...s].filter((x) => x !== id)) : new Set([...s, id]))),
    }),
    [ids],
  );
}

// useShown is the instrument as the page shows it. A swapped pair is named
// by its currencies, since its own name says them in the other order.
export function useShown(ins: Quote, swapped: boolean): Quote {
  return useMemo(() => {
    const shown = swapped ? invert(ins) : ins;
    return swapped && shown.pair ? { ...shown, name: pairLabel(shown.pair) } : shown;
  }, [ins, swapped]);
}

// code is what stands beside the name: a pair's currencies, or the ticker;
// empty when the name already says it.
export function code(ins: Quote): string {
  const c = ins.pair ? pairLabel(ins.pair) : ins.symbol;
  return c === ins.name ? "" : c;
}

// SwapButton turns a currency pair round; nothing else has one.
export function SwapButton({ ins, swaps, locale }: { ins: Quote; swaps: Swaps; locale: Locale }) {
  const { text } = locale;
  if (!ins.pair) return null;
  return (
    <button
      type="button"
      className="swap"
      aria-label={text.market.flip}
      title={text.market.flip}
      onClick={() => swaps.toggle(ins.id)}
    >
      {text.market.flipMark}
    </button>
  );
}
