export const unknown = "–"; // in place of a value

// formatPrice keeps five significant digits, and none after the point
// from 1000 up: 7,066 · 77.730 · 4.8830.
export function formatPrice(v: number | null, locale: string): string {
  if (v === null) return unknown;
  const opts: Intl.NumberFormatOptions =
    Math.abs(v) >= 1000
      ? { maximumFractionDigits: 0 }
      : { minimumSignificantDigits: 5, maximumSignificantDigits: 5 };
  return new Intl.NumberFormat(locale, opts).format(v);
}

// Both locales use uppercase English compact suffixes for changes.
export function formatChange(v: number | null, asAmount: boolean, locale: string): string {
  if (v === null) return unknown;
  const a = Math.abs(v);
  const digits: Intl.NumberFormatOptions =
    !asAmount && a < 10
      ? { minimumFractionDigits: 2, maximumFractionDigits: 2 }
      : !asAmount && a < 100
        ? { minimumFractionDigits: 1, maximumFractionDigits: 1 }
        : { notation: "compact", maximumSignificantDigits: 3 };
  const n = new Intl.NumberFormat(digits.notation === "compact" ? "en" : locale, {
    signDisplay: "exceptZero",
    ...digits,
  }).format(v);
  return asAmount ? n : `${n}%`;
}

// formatVolume shortens a count of units in the locale's own way, such as 39.6M.
export function formatVolume(v: number | null, locale: string): string {
  if (v === null) return unknown;
  return new Intl.NumberFormat(locale, {
    notation: "compact",
    maximumSignificantDigits: 4,
  }).format(v);
}

// priceStep is the smallest difference formatPrice can show for values of
// this size, for an axis that must not repeat a label.
export function priceStep(values: readonly (number | null)[]): number {
  const last = values.filter((v) => v !== null && v !== 0).at(-1) ?? 1;
  const v = Math.abs(last);
  return v >= 1000 ? 1 : 10 ** (Math.floor(Math.log10(v)) - 4);
}
