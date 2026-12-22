import "./pages.css";
import "./phone.css";
import type { Copy } from "@d0u9/keepsync";
import { type RefObject, useLayoutEffect, useRef } from "react";
import { LineChart } from "../chart/LineChart";
import type { Health } from "../health";
import { formatPrice, formatVolume } from "../market/format";
import { dayLine, invertLine, lineOf, rises } from "../market/line";
import type { Items, Line, Quote } from "../market/model";
import { type Group, groupOf, groups, position, trading } from "../market/quote";
import { moment } from "../market/time";
import { instrumentHref } from "../route";
import { fill, type Locale } from "../text/locale";
import { HealthLine } from "./HealthLine";
import { LanguageSwitch } from "./LanguageSwitch";
import { Change, Session, Stale } from "./Summary";
import { code, SwapButton, type Swaps, useShown } from "./swaps";

interface Props {
  quotes: Copy<Items<Quote>>;
  lines: Copy<Items<Line>>;
  health: Health;
  now: number;
  phone: boolean;
  swaps: Swaps;
  locale: Locale;
  onLocale: (l: Locale) => void;
  place: RefObject<number>; // how far the list is scrolled, kept while an instrument is open
}

const phoneGroups: readonly Group[] = ["rates", "stocks", "others"];

// ListPage lists every instrument, by group, as a card that opens its page. It
// shows the last known prices even when they cannot be trusted, and says so.
export function ListPage(props: Props) {
  const { quotes, lines, health, phone, locale, onLocale, place, ...shared } = props;
  const { text } = locale;
  const el = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (el.current) el.current.scrollTop = place.current;
  }, [place]);
  const items = quotes.value?.items ?? [];
  return (
    <div
      ref={el}
      className={health === "good" ? "ins mks" : "ins mks untrusted"}
      onScroll={(e) => {
        place.current = e.currentTarget.scrollTop;
      }}
    >
      <header className="ins-head">
        <h1>{text.title}</h1>
        <LanguageSwitch locale={locale} onPick={onLocale} />
      </header>
      <HealthLine health={health} locale={locale} />
      {(phone ? phoneGroups : groups).map((group) => {
        const members = items.filter((q) => groupOf(q) === group);
        if (!members.length) return null;
        return (
          <section key={group}>
            <h2>{text.market[group]}</h2>
            <div className="mks-cards">
              {members.map((q) => (
                <Card
                  key={q.id}
                  quote={q}
                  line={lineOf(lines.value?.items, q.id)}
                  phone={phone}
                  locale={locale}
                  {...shared}
                />
              ))}
            </div>
          </section>
        );
      })}
    </div>
  );
}

interface CardProps {
  quote: Quote;
  line: Line | undefined; // loaded apart, so it may come later
  swaps: Swaps;
  now: number;
  phone: boolean; // a short row
  locale: Locale;
}

function Card({ quote, line, swaps, now, phone, locale }: CardProps) {
  const { text } = locale;
  const swapped = swaps.has(quote.id);
  const ins = useShown(quote, swapped);
  const facts = [
    [text.market.previousClose, formatPrice(ins.previous_close, locale.tag)],
    ...(ins.day_volume === null
      ? []
      : [[text.market.volume, formatVolume(ins.day_volume, locale.tag)]]),
  ];
  return (
    <div className="mks-card">
      <div className="mks-row">
        <span className="mks-name">
          <a href={instrumentHref(ins.id)}>{ins.name}</a> <span className="muted">{code(ins)}</span>
        </span>
        <span className="mks-state muted">
          <Stale stale={ins.stale} locale={locale} />
          {!phone && <Session ins={ins} now={now} locale={locale} />}
          {phone && !ins.pair && <OpenMark open={trading(ins, now)} locale={locale} />}
          <SwapButton ins={ins} swaps={swaps} locale={locale} />
        </span>
      </div>
      <div className="mks-row">
        <span className="mks-price">{formatPrice(ins.price, locale.tag)}</span>
        <Change ins={ins} locale={locale} />
      </div>
      <Spark ins={ins} line={line && swapped ? invertLine(line) : line} exact={!phone} />
      <Band
        label={text.market.day}
        low={ins.day_low}
        high={ins.day_high}
        ins={ins}
        locale={locale}
      />
      <Band
        label={text.market.year}
        low={ins.low_52w}
        high={ins.high_52w}
        ins={ins}
        locale={locale}
      />
      <div className="mks-row mks-small muted">
        {facts.map(([label, value]) => (
          <span key={label}>
            {label} {value}
          </span>
        ))}
      </div>
      <div className="mks-small muted">
        {ins.as_of && fill(text.market.asOf, { t: moment(ins.as_of, ins.timezone, locale.tag) })}
      </div>
    </div>
  );
}

// OpenMark is the dot before an instrument: lit while its market is open.
function OpenMark({ open, locale: { text } }: { open: boolean; locale: Locale }) {
  return (
    <span
      className={open ? "mk-state open" : "mk-state"}
      title={open ? text.market.trading : text.market.closed}
    />
  );
}

interface SparkProps {
  ins: Quote;
  line: Line | undefined;
  exact: boolean; // a row's chart is too small for every point
}

// Spark is the trading day's line, across its session when it lies in that.
function Spark({ ins, line, exact }: SparkProps) {
  const drawn = line ? dayLine(line, ins) : { points: [], base: null };
  const { session } = ins;
  return (
    <LineChart
      className={`spark ${rises(drawn) ? "up" : "down"}`}
      points={drawn.points.map(([t, v]) => [Date.parse(t), v])}
      base={drawn.base ?? undefined}
      span={session ? [Date.parse(session.start), Date.parse(session.end)] : undefined}
      exact={exact}
    />
  );
}

interface BandProps {
  label: string;
  low: number | null;
  high: number | null;
  ins: Quote;
  locale: Locale;
}

// Band marks the price between a low and a high.
function Band({ label, low, high, ins, locale }: BandProps) {
  const at = position(ins.price, low, high);
  return (
    <div className="mks-band mks-small">
      <span className="muted">{label}</span>
      <span>{formatPrice(low, locale.tag)}</span>
      <span className="mks-track">{at !== null && <i style={{ left: `${at}%` }} />}</span>
      <span>{formatPrice(high, locale.tag)}</span>
    </div>
  );
}
