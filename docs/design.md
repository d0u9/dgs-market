# Design

Status: agreed and built.

dgs-market shows quotes and instrument charts. One Go binary reads market data
from one source, keeps it in memory and answers pages through keepsync.

```text
source ──▶ adapter ──▶ market model ──▶ feed ──▶ keepsync server ──▶ page
           the only part that
           knows the source
```

## Goals

- **Changing the source changes one adapter.** The core, the server, the page
  and saved links stay as they are.
- Data is fetched only while a page follows it.
- The page shows separately that the connection is lost and that the data is
  old.

Not in the first version: signals, alerts, stored history, watchlist editing,
trading, sign-in, several sources at once, and sources that push.

## Ownership

| Fact | Owner | Copy held by |
| --- | --- | --- |
| Prices and bars | The source | The feed, in memory; the page |
| Meaning and shape of a quote and a bar | `internal/market` | None: every layer uses it |
| Which instruments exist | The source, through its adapter | As prices |
| What is being looked at | The page | The server, while the stream is open |
| Connection protocol | keepsync | `internal/syncserver` implements it |
| Configuration | The deployment | Read once at start |
| Range, view and swapped pairs | The page | None |
| The language the user picked | The browser | The page |

## The market model

`internal/market` owns the types that everything above the adapters uses,
including the JSON the page receives. It belongs to this project and follows no
source's format.

- **Quote**: one instrument now. `id`, `name`, `category`, `symbol`, `pair`,
  `currency`, `timezone`; the price and when it was made; the previous close; the
  day's open, high, low and volume; the 52-week high and low; the session; and
  `link`, an https page about it that people can open.
- **Lines**: one instrument's two small charts. The trading day so far, with the
  price its change is measured from, and the closes of the last seven days.
- **Bars**: one instrument's completed trading days, oldest first, none left out
  between the first and the last, adjusted for splits and not for dividends.

Things that are easy to get wrong:

- **The session may be the next one.** Soon after a session ends, a source may
  already give the one to come. Only the page's clock says whether it is on, and a
  chart must not assume that the day's prices lie inside it.
- **The day's line has its own base.** It is loaded apart from the quote, so just
  after a day changes the two are about different days for some minutes. A line is
  drawn against its own base, never against the quote's previous close.
- **The lines end before now.** They hold finished intervals. The page adds the
  quote's price as the last point, if it is later than the line's end. On the
  day's line it does so only while the line's base equals the quote's previous
  close: otherwise the line is still yesterday's, and today's price would be
  drawn at its end.
- **The day in progress is not in the bars.** The page makes it from the quote.
  Its date, in the exchange's zone, is that of the middle of its session, since some
  start on the evening before, or of the price when that is from before it. It is left
  out when the bars already have that date, and when the previous close is unknown:
  then a day may be missing between the two.

### Freshness

Each quote, each pair of lines and each history has `fresh_until`: when the
source should have something newer, or null when it does not say. It belongs to
the item, because items differ: a closed market's price stays right until the
market opens, while one instrument may stop updating among many that do.

`internal/market` alone judges it. A value answers "what do you say at this
time?" with the JSON for the page, in which each item has `stale`, and with the
next time that answer changes. `fresh_until` itself is not sent: a source renews
it while nothing else changes, and every renewal would send everything again. The page never compares times to judge it, since
its clock may be wrong.

Rules every adapter meets. `TestAdapters` tries unknown values, a missing instrument
and failures; the constructors check ids, numbers, currencies, time zones and order:

- **Unknown is null.** A source that lacks a value gives null, never zero or a
  guess. The page leaves out what is null.
- **An id belongs to this project.** It names the same instrument after a
  change of source, because links contain it. An adapter maps it to the
  source's own symbol.
- **Nothing derived.** Change, percent, whether the market trades, weekly bars
  and indicators are computed in the page from the model.
- **A currency is an ISO 4217 code or null.** Some sources quote in hundredths,
  such as pence. An adapter that does not convert such a unit gives null: a
  number without a currency is incomplete, one with the wrong currency is false.
- **Listed though not loaded.** An instrument the source knows of but has no price
  for yet is in the quotes, with a null price.
- **One constructor for each type** checks unique ids, finite numbers, time zones
  and time order. No invalid value enters the core.

## The source layer

One interface, in `internal/market`:

```go
// Source is where market data comes from. It does not retry and is safe for
// concurrent use. It keeps nothing but parts of its answers, where a service has
// to be spared.
type Source interface {
	Quotes(ctx context.Context) (Quotes, error)
	Lines(ctx context.Context) (Lines, error)
	// Bars gives the whole history. early, unless nil, is told once of its newest days,
	// when they are there before it is known whether that is all.
	Bars(ctx context.Context, id ID, early func(Bars)) (Bars, error)
}
```

`ErrMissing` means the source does not have that instrument. Any other error
means the attempt failed.

**An adapter owns** addresses, credentials, wire formats and their validation,
symbols, units, time zones, request limits, and combining several upstream
calls into one value.

**An adapter never decides** when to fetch, how long to keep data, when to
retry or what the page shows. The feed and the page do, the same way for every
source.

Each adapter is one directory, `internal/source/<name>/`. `internal/source`
holds the registry, the only list of adapters. The configuration names one, and
the adapter parses its own `options`, which reach it unread:

```yaml
source:
  kind: hub
  options:
    base_url: https://hub.example.test/webhook/hub
    token_env: HUB_TOKEN
    max_response_bytes: 16777216
    symbol_page: https://quotes.example.test/{symbol}
```

A credential is an environment variable that an option ending in `_env` names.

### First adapters

- **`hub`** reads the data hub described below.
- **`udf`** reads any service that speaks TradingView's UDF protocol: [udf.md](udf.md).
  A service always has standard UDF, for any client, and may have a richer layer of our
  own on top: [udf-contract.md](udf-contract.md#two-layers).
- **`sample`** reads invented data from files. It serves the demo and the tests,
  and shows that the interface fits more than one source.

### The `hub` adapter

The hub collects market data from a provider, keeps it and answers over HTTP. All
its answers have one envelope; what an item holds is declared by the hub. The
hub's own invented samples are the adapter's tests.

| Method | Request | Why this one |
| --- | --- | --- |
| `Quotes` | `GET quote` | The published answer: one stored row, cheap to ask often |
| `Lines` | `GET trading-day` and `GET price-1h` | The same, joined by id |
| `Bars` | `GET query?channel=price-1d&in=all&subject=<id>` | `GET price-1d` has only the last month, of every instrument |

One bearer token, with grants for `quote`, `trading-day`, `price-1h`, `price-1d`
and `query`.

| Model | From the hub |
| --- | --- |
| `name`, `symbol`, `category`, `timezone` | `objects.instrument.<id>`. A category this project does not know becomes `other` |
| `pair` | `base` and `quote` of that object |
| `currency` | `units.price`, if it is three capital letters. `XXX`, the code for no currency, becomes null |
| price, day, 52 weeks | The fields of the same name. Absent and null both become null |
| `link` | The option `symbol_page` with the object's `symbol` in it. Without the option, null |
| `as_of`, session | `priced_at`; `session_start` and `session_end` |
| The day's line and its base | `prices` and `previous_close` of `trading-day` |
| The week's line | `points` of `price-1h` |
| `fresh_until` | The item's own. Of the two lines, the earlier |
| Bars | `points` of `price-1d`, from the start of the last range in `covers` |

- **A gap ends the history.** `covers` says where nothing is missing. With a hole
  in it, only what follows the last hole is used: sparse days would pass for a
  week.
- **Not loaded yet.** An item whose `fetched_at` is null becomes a quote without a
  price. For bars it is a failure, so that it is asked for again soon.
- **Status codes.** The query answers 400 for an unknown instrument, with a text
  that starts with `subject:`; that alone is `ErrMissing`. Any other status than
  200 is a failure: 401 and 403 are a wrong token or grant, 413 an answer over the
  hub's own limit, 503 a hub that has published nothing yet.
- **Lines need both answers.** If one of the two fails, the load fails and the
  last lines stay.
- **No schema library.** Typed decoding and the model's constructors check every
  field that is used. The hub may add fields, so
  unknown ones are ignored.

Known limits, all of the source: after a split, days older than a month keep the
old prices until the next UTC day; an exchange rate has no opening price, so no
candles.

### Changing the source

1. Add `internal/source/<name>/` and its line in the registry.
2. Add its fake upstream to the shared adapter test and pass it.
3. Change `source` in the configuration.

A source without a list of instruments, such as a price API, takes the list in
its options: each id with its symbol, name and category.

What a change cannot hide: a source with less data leaves gaps on the page, and
one with different ids needs them mapped or old links stop working. A source
that offers a *new* kind of fact, such as an order book, is a change to the
model, not only an adapter.

## The feed

`internal/feed` holds *topics*: a name, how often to refresh it and how to load
it. It does not know what they are about. `internal/app` registers three kinds:

| Name | Content | Followed by | Refresh |
| --- | --- | --- | --- |
| `quotes` | Every instrument now | Both pages | 30 s |
| `lines` | Every instrument's small charts | Both pages | 2 min |
| `bars/<id>` | One instrument's days | The instrument page | 30 min |

Quotes change every minute and are small. Lines change every few minutes and are
many times larger, so they are apart: together, every new price would send every
line again.

An interval must be shorter than the freshness a source leaves when it is asked,
or good data looks stale. A simulation with the hub's own scheduling and
publishing code, over open and closed markets and with a third of its fetches
failing, showed no false `stale` at these intervals; asking for bars once an hour
did, 10% of the time.

- **Loaded on demand.** The first follower loads a topic; later ones share the
  same load and value. While followed, it refreshes at its interval.
- **Something first.** A load may give a part before it is complete, such as the newest
  days of a long history. A topic without a value shows it at once; one that has a value
  keeps that until the load is complete, so nothing shrinks. When the rest fails, the
  part stays and the load is tried again like a failed refresh.
- **Kept briefly.** The page closes its stream and states again whenever it
  follows something else, so an unfollowed topic stays for a configured time.
  After that it is dropped.
- **A failed refresh keeps the value** and tries again after a growing delay. The
  followers hear of it from the second failure in a row on, since a source that
  restarts is no news while its data is still fresh. Without a value they hear at
  once.
- **Content that changes with time.** A loaded value says what it is now and when
  that will change next. At that time the feed asks again and tells the
  followers, also while a load hangs. That is how `stale` reaches the page.
- **Version.** A hash of what the page receives, `stale` included. It
  needs nothing from the source and is the same after a restart, so an
  unchanged copy is not sent again.
- **Memory.** A history of a century takes about 5 MB. Only instruments that exist
  have one, so the source's list bounds the total.
- **Limits.** Topics held, loads at once and things per statement are bounded by
  configuration. There is no sign-in, so any page that reaches the server can
  ask for any id.

## The keepsync server

`internal/syncserver` implements keepsync's `PROTOCOL.md` at a pinned commit and
runs its samples in the tests. It knows topics only by name.

- There are no identities and no requests, so rules 5 to 10 for servers do not
  apply. A statement that carries requests is refused with 400.
- The first message goes out at once with what is in memory. The rest follows
  as it loads.
- `ErrMissing` or an unknown name becomes the problem `missing`; any other
  failure becomes `failed`, which leaves the page its copy. The text a page
  receives never contains an address or a source's answer.
- `change` is not used: every fact is a whole value.
- Streams are not compressed yet. A century of days is 2.2 MB of JSON and 0.5 MB
  with gzip, at 1 MB of memory for each stream (see "Open").

## The page

React and TypeScript in `web/`, embedded in the binary. Two routes, after `#` in
the address: `#/`, the list, and `#/<id>` or `#/<id>/<view>`, one instrument.

The list follows `quotes` and `lines`. An instrument's page follows both, for the
ranges of a day and a week, and its own `bars/<id>`. The quotes speak for the page as
a whole; the other two add to it only that the source is failing.

| What happened | How the page knows | What it shows |
| --- | --- | --- |
| Not loaded yet | No value, no problem | Loading |
| Connection lost | `trusted` is false | The last values, marked as disconnected |
| Source failing | Problem `failed` | The last values, marked as failing |
| One instrument not updating | Its item says `stale` | Its last values, marked as old |
| No price yet | Its price is null | The instrument, without numbers |
| No such instrument | Problem `missing` | Not found |
| The page itself fails | An error while it is drawn | A message in its place |

Whether a market is trading now uses the page's clock: an error there mislabels
a session and nothing more. Text lives in the `en` and `zh-CN` catalogs.
The page opens in the browser's language. A button switches to the other one, and
the browser keeps that choice.

Which of green and red is a rise differs between countries, so the deployment
says it. The server gives it as a stylesheet, `/page.css`, which the browser loads
before the page draws.

### Charts and computation

From the bottom up:

| In `web/src` | Concern | May import |
| --- | --- | --- |
| `market` | The shapes the server sends, and what is computed from them: change, weeks, the day in progress, indicators, number formats | None here |
| `health.ts` | How the page's data is as a whole | None here |
| `route.ts`, `phone.ts`, `now.ts` | The address, the size of the screen, the clock | None here |
| `text` | The catalogs and the choice of one | `health.ts` |
| `language.ts` | The language the user picked | `text` |
| `chart` | Draws a description of panes and series; one renderer knows the library | `market`, `text` |
| `views` | One way to look at an instrument each: describes panes, draws nothing | `chart`'s types, `market`, `text` |
| `pages` | The list and the instrument page, and their controls | All of the above but `language.ts` |
| `App.tsx`, `main.tsx` | Following data and choosing the page; the entry point | All of the above |

`views/registry.ts` is the only list of views. Every view is offered for every
instrument.

## Configuration

One YAML file, `version: 1`. `internal/config` reads it and knows no section: each
module declares its own, with its keys and checks, and `internal/app` names them. It holds the listen address,
allowed host names, which colour a rise has, log level and format, the source, refresh and retry
intervals, how long an unfollowed topic stays, the heartbeat and the limits.
The page uses the settings keepsync recommends. `config.example.yaml` holds the recommended values;
the code has none.

## Modules

From the bottom up. `TestImports` reads this table and checks the code against it.

| Module | Concern | May import from here | Libraries |
| --- | --- | --- | --- |
| `internal/market` | The model and the `Source` interface | None | None |
| `internal/feed` | Loading, refreshing and keeping topics | None | None |
| `internal/config` | Read the file into the sections that modules declare | None | Any |
| `internal/source/<name>` | One adapter | `internal/market` | Any |
| `internal/source` | The registry | `internal/market`, `internal/source/<name>` | None |
| `internal/syncserver` | The keepsync protocol | `internal/feed` | None |
| `internal/httpserver` | Routes, host check, the page's files | None | None |
| `web` | The page, embedded | None | None |
| `internal/app` | Wiring, settings and topic kinds; the composition root | `internal/config`, `internal/feed`, `internal/httpserver`, `internal/market`, `internal/source`, `internal/syncserver`, `web` | None |
| `cmd/dgs-market` | Flags, output, exit code | `internal/app` | None |
| `internal/guard` | Checks of the rules in `AGENTS.md`; tests only | None | None |

## Deployment

One container, read-only, with the configuration mounted. The reverse proxy must
not buffer `text/event-stream`, and should offer HTTP/2: over HTTP/1.1 a browser
opens only a few connections to one host, and each visible tab holds one.

**Releases roll.** There are no version tags in Git. `.github/workflows/image.yml`
takes the last commit of each push to `master`, runs the checks, runs the image on
each platform with the demo, and publishes it to `ghcr.io/d0u9/dgs-market`:

| Tag | Moves | Meaning |
| --- | --- | --- |
| The major version, such as `1` | With each release | Safe to follow: a deployment keeps working |
| `latest` | With each release | The newest build, whatever its major version |
| `sha-<commit>` | Never | One build, to pin or go back to |

- **`MAJOR` in the workflow owns the major version.** A change that a deployment
  cannot take as it is, such as a new configuration format, raises it in the same
  commit. The old tag then stays at its last build. `TestMajor` keeps the README in
  step.
- **Going back.** Running the workflow of an older commit again moves the rolling tags
  to the image that commit already has.
- **Nothing here deploys.** When to pull is the deployment's choice.
- **Base images are pinned.** Their fixes arrive when the pin is changed.

## Open

- **Display order.** The page shows instruments in the order the source gives. The
  hub sends its configured order, but its rules say that order means nothing. The
  hub should promise it; the list has one author there, and a second list here
  would have to follow it.
- **Compressed streams.** Not tried: whether every browser shows a compressed stream
  without delay.
- Sources that push. The interface is pull only, so a price is late by up to one
  interval; the hub itself asks for prices once a minute. Push would extend `Source` and the feed, not the page.
