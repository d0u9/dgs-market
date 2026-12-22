import type { Copy, LinkState } from "@d0u9/keepsync";
import { healthOf } from "./health";
import { formatPrice } from "./market/format";
import type { Items, Quote } from "./market/model";
import { moment } from "./market/time";
import type { Locale } from "./text/locale";

interface Props {
  copy: Copy<Items<Quote>>;
  link: LinkState;
  locale: Locale;
}

// QuoteList shows the last known prices even when they cannot be trusted, and
// says so.
export function QuoteList({ copy, link, locale }: Props) {
  const { text } = locale;
  const health = healthOf(copy, link);
  return (
    <main>
      <h1>{text.title}</h1>
      <p role="status" className={`health ${health}`}>
        {text.health[health]}
      </p>
      <ul className={health === "good" ? "quotes" : "quotes untrusted"}>
        {copy.value?.items.map((q) => (
          <Row key={q.id} quote={q} locale={locale} />
        ))}
      </ul>
    </main>
  );
}

function Row({ quote: q, locale: { tag, text } }: { quote: Quote; locale: Locale }) {
  return (
    <li className={q.stale ? "stale" : undefined}>
      <span className="name">{q.name}</span>
      <span className="price">
        {q.price === null ? text.noPrice : formatPrice(q.price, tag)}
        {q.price !== null && q.currency && <small>{q.currency}</small>}
      </span>
      <span className="symbol">{q.symbol}</span>
      <span className="time">
        {q.stale && <strong>{text.stale}</strong>}
        {q.as_of && <time dateTime={q.as_of}>{moment(q.as_of, q.timezone, tag)}</time>}
      </span>
    </li>
  );
}
