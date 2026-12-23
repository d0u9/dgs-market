import { formatChange, formatPrice, formatVolume } from "../market/format";
import type { Quote } from "../market/model";
import { changePct, delta, trading } from "../market/quote";
import { moment } from "../market/time";
import { fill, type Locale } from "../text/locale";
import { code, SwapButton, type Swaps } from "./swaps";

interface Props {
  ins: Quote;
  swaps: Swaps;
  now: number;
  locale: Locale;
}

const direction = (v: number | null) => (v === null || v === 0 ? "" : v > 0 ? "up" : "down");

// Change is today's change as an amount and in percent.
export function Change({ ins, locale }: { ins: Quote; locale: Locale }) {
  const change = delta(ins.price, ins.previous_close);
  return (
    <span className={`ins-change ${direction(change)}`}>
      <span>{formatChange(change, true, locale.tag)}</span>
      <span>{formatChange(changePct(ins), false, locale.tag)}</span>
    </span>
  );
}

// Stale marks what the source should have renewed by now.
export function Stale({ stale, locale }: { stale: boolean; locale: Locale }) {
  return stale ? <strong className="stale alarm">{locale.text.stale}</strong> : null;
}

// Session says whether the market is open, where it has sessions.
export function Session({ ins, now, locale }: { ins: Quote; now: number; locale: Locale }) {
  if (!ins.session) return null;
  return <span>{trading(ins, now) ? locale.text.market.trading : locale.text.market.closed}</span>;
}

// Elsewhere opens the instrument where the data comes from, named by its host.
function Elsewhere({ link, locale }: { link: string; locale: Locale }) {
  const host = new URL(link).host;
  return (
    <a
      className="elsewhere"
      href={link}
      target="_blank"
      rel="noreferrer"
      title={fill(locale.text.market.openAt, { host })}
    >
      {fill(locale.text.market.elsewhere, { host })}
    </a>
  );
}

// Headline is the instrument's name, price and change, and how current
// they are.
export function Headline({ ins, swaps, now, locale }: Props) {
  const subtitle = [code(ins), ins.currency].filter(Boolean).join(" · ");
  return (
    <>
      <h1>{ins.name}</h1>
      <SwapButton ins={ins} swaps={swaps} locale={locale} />
      <span className="muted">{subtitle}</span>
      <span className="ins-price">{formatPrice(ins.price, locale.tag)}</span>
      <Change ins={ins} locale={locale} />
      <span className="ins-state muted">
        <Stale stale={ins.stale} locale={locale} />
        <Session ins={ins} now={now} locale={locale} />
        {ins.as_of && (
          <span>
            {fill(locale.text.market.asOf, { t: moment(ins.as_of, ins.timezone, locale.tag) })}
          </span>
        )}
        {ins.link && <Elsewhere link={ins.link} locale={locale} />}
      </span>
    </>
  );
}

// known leaves out a figure the instrument does not have.
const known = (v: number | null, fact: readonly [string, string]) => (v === null ? [] : [fact]);

// Facts are the day's and the year's figures.
export function Facts({ ins, locale }: { ins: Quote; locale: Locale }) {
  const { text } = locale;
  const price = (v: number | null) => formatPrice(v, locale.tag);
  const facts: (readonly [string, string])[] = [
    [text.market.previousClose, price(ins.previous_close)],
    ...known(ins.day_open, [text.market.open, price(ins.day_open)]),
    [text.market.dayRange, `${price(ins.day_low)} – ${price(ins.day_high)}`],
    [text.market.yearRange, `${price(ins.low_52w)} – ${price(ins.high_52w)}`],
    ...known(ins.day_volume, [text.market.volume, formatVolume(ins.day_volume, locale.tag)]),
  ];
  return (
    <dl className="ins-facts">
      {facts.map(([label, value]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}
