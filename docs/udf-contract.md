# The UDF contract

This is all that dgs-market and a service that gives it data know of each other. **Either
side may change everything behind it. The contract itself does not change.** A change needs
the owner's permission given for that change, and may only add something that a service can
leave out.

How dgs-market uses it is in [udf.md](udf.md).

## Two layers

**This is the most important part of the contract.** A service has a standard layer that
anyone can use, and may have a richer one on top for readers that know it.

```
                 any UDF client        dgs-market
                       |                |      |
  extension            |                |   /overview          many symbols, ready to show
  ---------------------|----------------|----------------------------------------------
  standard UDF      /symbols, /history ---                     one symbol, its bars
```

| | Standard layer | Extension layer |
| --- | --- | --- |
| What it is | TradingView's [UDF](https://www.tradingview.com/charting-library-docs/latest/connecting_data/UDF), and of that only what every service has | Requests of our own |
| For | Any software that speaks UDF, and the most basic use | Readers that know it, such as dgs-market |
| A service | Always has it, whole | May have it |
| Made for | One symbol, with much data | What the standard layer does badly: little data about many symbols |

These rules keep the two apart:

1. **The standard layer is always there, and is enough.** A client that knows only UDF
   works with the service, without knowing that there is an extension.
2. **The extension never changes the standard layer.** It adds requests. It adds no field
   or parameter to a standard request, and gives none another meaning.
3. **The extension has what UDF requires, and further data as it is needed.** Where both
   layers say something, they say the same.
4. **It is written the way UDF is**, with UDF's names where UDF has one.
5. **It is said, not guessed.** The reader's configuration says whether a service has the
   extension. When it has, a failure of the extension is a failure, and the reader does not
   go on with the standard layer in its place.

The reader needs both for its two pages: the page of one instrument reads its history from
the standard layer, and the first page reads all instruments from the extension.

## The standard layer

Two requests, by GET, below one base address. With a token, each request of either layer
has `Authorization: Bearer <token>`.

### `/symbols?symbol=<symbol>`

What a symbol is.

| Field | | Meaning |
| --- | --- | --- |
| `name` | Required | The code, as people read it |
| `timezone` | Required | The exchange's, an IANA name |
| `ticker` | Optional | What `/history` is asked with; without it, the symbol |
| `description` | Optional | The name; without it, `name` |
| `type` | Optional | `stock`, `index`, `forex`, `commodity`, `bond`, `crypto`; anything else is other |
| `session` | Optional | The hours, in UDF's form, such as `0930-1600` |
| `supported_resolutions` | Optional | Has `D` or `1D`, and `5` where there are 5-minute bars |

An unknown symbol: status 404, or `{"s": "error"}`.

### `/history?symbol=<ticker>&resolution=<resolution>&from=<time>&to=<time>`

The bars that begin from `from` up to but not including `to`. The resolution is `5`, or
the daily one as `/symbols` writes it. Times are Unix seconds.

| Field | | Meaning |
| --- | --- | --- |
| `s` | Required | `ok`, `no_data` when there are none, or `error` |
| `t` | Required with `ok` | When each bar begins, in order, none twice. A day: midnight UTC of its date |
| `c` | Required with `ok` | The closes |
| `o`, `h`, `l`, `v` | Optional | The rest, each as long as `t`. A value that is not known is null |

- **Prices are adjusted for splits**, all of them or none in one answer.
- **The bar in progress** may be there, as the last one.

## The extension layer

One request, by GET, below the same base address.

### `/overview?symbols=<symbol>,<symbol>`

All that a list shows of many symbols, in one answer. It has the form of UDF's `/quotes`:

```json
{"s": "ok", "d": [
  {"n": "AAA", "s": "ok", "v": {
    "symbol": {"name": "AAA", "ticker": "aaa", "timezone": "America/New_York", "session": "0930-1600"},
    "trading_day": 1767571200, "lp": 12.5, "lp_time": 1767623700, "prev_close_price": 12.1,
    "open_price": 12.2, "high_price": 12.6, "low_price": 12.1, "volume": 5000,
    "price_52_week_high": 15.0, "price_52_week_low": 9.5,
    "day": {"t": [1767623400, 1767623700], "c": [12.4, 12.5]},
    "week": {"t": [1767384000, 1767621600], "c": [12.1, 12.5]},
    "fetched_at": 1767623940, "fresh_until": 1767624600
  }},
  {"n": "BBB", "s": "error", "errmsg": "unknown_symbol"}
]}
```

`d` has one entry for each symbol asked for, in that order. `n` is the symbol as it was
asked for. An entry with `s` `error` is about that symbol only.

| Field of `v` | | Meaning |
| --- | --- | --- |
| `symbol` | Required | What `/symbols` answers |
| `trading_day` | Required with a price | The newest day there are prices of, as `t` of its daily bar |
| `lp`, `lp_time` | Optional | The price now, and the beginning of the 5-minute bar it is from; no time when it is from a daily bar |
| `prev_close_price` | Optional | The close of the trading day before that of `lp` |
| `open_price`, `high_price`, `low_price`, `volume` | Optional | Of the trading day of `lp`, so far |
| `price_52_week_high`, `price_52_week_low` | Optional | Of 52 weeks, that day included |
| `day` | Optional | The 5-minute bars of that day, as `t` and `c` |
| `week` | Optional | At least the last seven days, as `t` and `c`: when each hour begins, and its last price |
| `fetched_at` | Optional | When the price was last fetched where it is from, changed or not; null when it never was |
| `fresh_until` | Optional | After this the price counts as old, since it should have been fetched again. It moves on while the market is closed too |

`lp_time` cannot tell that a service has stopped collecting: it is old whenever a market is
closed. `fetched_at` and `fresh_until` can, and are there also when the price is held back.

As in `/history`, the last bar and the last hour may be in progress. An entry with the
`errmsg` `unknown_symbol` is of a symbol the service does not know.

What is not known is left out or null. The change of the day is not sent: it follows from
`lp` and `prev_close_price`.

## What an answer promises

Of both layers:

- **Nothing rather than something wrong.** What the service is not sure of is left out.
- **Daily bars have no hidden gap.** Where a trading day is missing or not sure, the
  answer ends before it, though later days are known.
- **An error is an error.** A service that cannot answer says so, and never gives an empty
  or a shortened answer in its place.

Not every service keeps these. dgs-market therefore checks what it can: a day with
5-minute bars and no daily one is a gap, and a gap measures nothing. A service does the same
in `/overview`: with a gap before the day, it leaves out the previous close and the 52 weeks.

## Who may change what

| | Free to change |
| --- | --- |
| A service | Where its data comes from, its tables, its schedule, how it checks |
| dgs-market | What it works out, how it keeps and shows it |
| Neither | The requests of both layers, their fields and what those mean |
