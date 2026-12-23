import "./pages.css";
import "./phone.css";
import type { Copy } from "@d0u9/keepsync";
import { useMemo, useRef, useState } from "react";
import { Chart } from "../chart/Chart";
import type { Health } from "../health";
import { invertLine, lineOf } from "../market/line";
import type { Bars, Items, Line, Quote } from "../market/model";
import { invertBars } from "../market/quote";
import { inProgress, withToday } from "../market/today";
import { listHref } from "../route";
import { fill, type Locale } from "../text/locale";
import { viewFor } from "../views/registry";
import type { ViewDefinition } from "../views/types";
import { Controls, type Settings } from "./Controls";
import { barsPicture, intradayPicture, isIntraday, type Picture } from "./drawing";
import { useFullscreen } from "./fullscreen";
import { HealthLine } from "./HealthLine";
import { LanguageSwitch } from "./LanguageSwitch";
import { Facts, Headline, Stale } from "./Summary";
import { type Swaps, useShown } from "./swaps";
import { useTurnedInput } from "./turned";
import { useNoPageZoom } from "./zoom";

interface Props {
  id: string;
  view: string | null;
  quotes: Copy<Items<Quote>>;
  lines: Copy<Items<Line>>;
  bars: Copy<Bars>;
  health: Health;
  now: number;
  phone: boolean;
  swaps: Swaps;
  locale: Locale;
  onLocale: (l: Locale) => void;
}

// InstrumentPage is one instrument's page: its figures, and the chosen view
// over its bars.
export function InstrumentPage(props: Props) {
  const { id, quotes, health, locale } = props;
  const quote = useSame(quotes.value?.items.find((q) => q.id === id));
  if (quote) return <Page {...props} quote={quote} />;
  return (
    <div className="ins">
      <header className="ins-head">
        <a href={listHref}>{locale.text.market.back}</a>
        <LanguageSwitch locale={locale} onPick={props.onLocale} />
      </header>
      <HealthLine health={health} locale={locale} />
      {quotes.value && <p className="alarm">{fill(locale.text.market.notFound, { id })}</p>}
    </div>
  );
}

// useSame keeps the object it had while a new one says the same. A message holds
// every instrument, and one that did not change must not be drawn again: that
// would take the values from under a finger.
function useSame<T>(value: T): T {
  const kept = useRef(value);
  if (JSON.stringify(kept.current) !== JSON.stringify(value)) kept.current = value;
  return kept.current;
}

function Page(props: Props & { quote: Quote }) {
  const { id, quote, lines, bars, health, swaps, now, phone, locale } = props;
  const swapped = swaps.has(id);
  const ins = useShown(quote, swapped);
  const [wanted, toggleFull] = useFullscreen();
  const full = phone && wanted;
  const root = useRef<HTMLDivElement>(null);
  useTurnedInput(root, full);
  useNoPageZoom(phone);
  const classes = ["ins", full && "full", health !== "good" && "untrusted"];
  return (
    <div className={classes.filter(Boolean).join(" ")} ref={root}>
      <header className="ins-head">
        <a href={listHref}>{locale.text.market.back}</a>
        <Headline ins={ins} swaps={swaps} now={now} locale={locale} />
        <LanguageSwitch locale={locale} onPick={props.onLocale} />
      </header>
      <HealthLine health={health} locale={locale} />
      <Facts ins={ins} locale={locale} />
      <Body
        ins={ins}
        swapped={swapped}
        view={viewFor(props.view)}
        lines={lines}
        bars={bars}
        now={now}
        phone={phone}
        full={full}
        onFull={toggleFull}
        locale={locale}
      />
    </div>
  );
}

interface BodyProps {
  ins: Quote;
  swapped: boolean; // ins is; the line and the bars are not yet
  view: ViewDefinition;
  lines: Copy<Items<Line>>;
  bars: Copy<Bars>;
  now: number;
  phone: boolean;
  full: boolean; // the chart fills a phone's screen
  onFull: () => void;
  locale: Locale;
}

// What an instrument opens with.
const initial: Settings = { range: "1Y", weekly: false, style: "candles", overlays: {} };

// shownRange is the chosen range, or the nearest one that can be shown:
// some views need bars, and without bars only the small charts are left.
function shownRange(range: Settings["range"], view: ViewDefinition, hasBars: boolean) {
  if (!hasBars) return isIntraday(range) ? range : "1D";
  return isIntraday(range) && !view.intraday ? "1M" : range;
}

function usePicture({ ins, swapped, view, lines, bars, locale }: BodyProps, s: Settings) {
  // Only a day's or a week's picture is drawn from the line.
  const wanted = isIntraday(s.range) ? lines.value?.items : undefined;
  const found = useSame(lineOf(wanted, ins.id));
  const line = useMemo(() => (found && swapped ? invertLine(found) : found), [found, swapped]);
  const days = useMemo(() => {
    if (!bars.value) return [];
    const { items } = bars.value;
    return withToday(swapped ? invertBars(items) : items, ins);
  }, [bars.value, swapped, ins]);
  const { range, weekly } = s;
  // Without opens there are no candles to draw, only closes.
  const candles = useMemo(() => days.some((d) => d.open !== null), [days]);
  const style = candles ? s.style : "line";
  const overlays = s.overlays[view.id] ?? view.defaults;
  const picture = useMemo((): Picture | null => {
    if (isIntraday(range))
      return view.intraday && line ? intradayPicture(ins, line, range, locale) : null;
    if (!days.length) return null;
    return barsPicture({ ins, days, range, weekly, view, style, overlays, locale });
  }, [ins, line, days, range, weekly, view, style, overlays, locale]);
  return { picture, days, candles };
}

function Body(props: BodyProps) {
  const { ins, view, lines, bars, now, phone, locale } = props;
  const [chosen, setChosen] = useState(initial);
  const [hover, setHover] = useState<number | null>(null);
  const hasBars = bars.problem?.kind !== "missing";
  const settings = { ...chosen, range: shownRange(chosen.range, view, hasBars) };
  const { picture, days, candles } = usePicture(props, settings);
  const intraday = isIntraday(settings.range);
  const source = intraday ? lines : bars;
  const loading = source.value === undefined && source.problem === null;
  return (
    <>
      <Controls
        id={ins.id}
        view={view}
        settings={settings}
        hasBars={hasBars}
        hasCandles={candles}
        onChange={(c) => setChosen((s) => ({ ...s, ...c }))}
        locale={locale}
      />
      {phone && <FullButton full={props.full} onFull={props.onFull} locale={locale} />}
      {picture?.spec.times.length ? (
        <>
          <Readout
            picture={picture}
            hover={hover}
            unfinished={!intraday && inProgress(ins, days, settings.weekly, now)}
            stale={(intraday ? lineOf(lines.value?.items, ins.id) : bars.value)?.stale ?? false}
            locale={locale}
          />
          <Chart spec={picture.spec} inside={phone} onHover={setHover} text={locale.text} />
        </>
      ) : (
        <p className="ins-empty">
          {loading ? locale.text.health.loading : locale.text.market.noChart}
        </p>
      )}
    </>
  );
}

// FullButton fills a phone's screen with the chart, sideways, and returns.
function FullButton({ full, onFull, locale }: Pick<BodyProps, "full" | "onFull" | "locale">) {
  const { text } = locale;
  const label = full ? text.market.exitFull : text.market.full;
  return (
    <button type="button" className="ins-full" aria-label={label} title={label} onClick={onFull}>
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <path d={full ? "M3 3l10 10M13 3L3 13" : "M2 6V2h4M10 2h4v4M14 10v4h-4M6 14H2v-4"} />
      </svg>
    </button>
  );
}

interface ReadoutProps {
  picture: Picture;
  hover: number | null;
  unfinished: boolean;
  stale: boolean; // the chart; the price says so itself
  locale: Locale;
}

// Readout is the values under the crosshair, or of the last bar.
function Readout({ picture, hover, unfinished, stale, locale }: ReadoutProps) {
  const last = picture.spec.times.length - 1;
  const i = hover !== null && hover >= 0 && hover <= last ? hover : last;
  return (
    <div className="ins-readout">
      <span>{picture.title(i)}</span>
      <Stale stale={stale} locale={locale} />
      {unfinished && i === last && (
        <span className="ins-unfinished">{locale.text.market.unfinished}</span>
      )}
      {picture.readings(i).map((r) => (
        <span key={r.label}>
          <span className={r.color ? `c-${r.color}` : "muted"}>{r.label}</span> {r.value}
        </span>
      ))}
    </div>
  );
}
