import { type Locale, nextLocale } from "../text/locale";

interface Props {
  locale: Locale;
  onPick: (l: Locale) => void;
}

// LanguageSwitch offers the next language, named in that language.
export function LanguageSwitch({ locale, onPick }: Props) {
  const next = nextLocale(locale);
  const { language } = new Intl.Locale(next.tag);
  return (
    <button type="button" className="language" lang={next.tag} onClick={() => onPick(next)}>
      {new Intl.DisplayNames([next.tag], { type: "language" }).of(language)}
    </button>
  );
}
