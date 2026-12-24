# The `udf` source

Status: built, with the extension `/overview`.
`hub` is still there; see "What is left".

What the two sides promise each other is in [udf-contract.md](udf-contract.md), and does
not change. This document is about our side.

dgs-market reads market data over HTTP in TradingView's
[UDF protocol](https://www.tradingview.com/charting-library-docs/latest/connecting_data/UDF).
Of the protocol it uses **only what every service has**. That was found by comparing
TradingView's public service with four open-source ones; what one of them lacks, or
fills in wrongly, is not used, even if the protocol has it.

## What is used

| Request | For |
| --- | --- |
| `GET /symbols?symbol=` | What an instrument is |
| `GET /history?symbol=&resolution=&from=&to=` | Everything with a price in it |

| Read from | Fields |
| --- | --- |
| `/symbols` | `name`, `ticker`, `description`, `type`, `timezone`, `session`, `supported_resolutions` |
| `/history` | `s`, `t`, `o`, `h`, `l`, `c`, `v` |

Daily bars are needed. The resolution `5` is used where a service lists it; without it
the small charts are empty. `D` and `1D` are the same, and are sent as the service
writes them.

## What is not used, and why

| Left out | Why |
| --- | --- |
| `/config` | `/symbols` lists the resolutions too |
| `/quotes` | Three of the four do not have it |
| `currency_code` | Two do not send it, and one puts the symbol there. The page shows a currency only for a rate, whose two are in its code: `USDAUD`, `USD/AUD` or `USDAUD=X` |
| Holidays and corrections | Most do not send them, and one gives them another name |
| `countback` | Most ignore it |
| `nextTime`, groups, search, marks | Not in all |
| Parameters and fields of one service only | Not UDF |

This is the standard layer. Of the extension layer it uses `/overview`; the two are
kept apart by the rules in [the contract](udf-contract.md#two-layers).

## Two pages, two layers

| Page | Needs | Asks |
| --- | --- | --- |
| The list | A little of every instrument | `/overview`, one request for all |
| One instrument | All days of one | `/history` |

Without `/overview` the list takes three requests for each instrument, 51 for 17. That
works with any UDF service, and is slow where each request costs the service much. The
option `overview` says whether a service has `/overview`. The answer goes through the same
code that shows prices worked out from bars.

## What is worked out from bars

| Value | From |
| --- | --- |
| Price | The close of the newest 5-minute bar, the one in progress included; without these bars, that of the newest daily bar |
| Its time | The start of that bar; of a daily bar, the end of its session once that is over |
| Day's open, high, low, volume | The 5-minute bars of that trading day |
| Previous close | The last daily bar before that trading day |
| 52 weeks | The daily bars of 52 weeks and the day so far |
| Session | The hours of `session` in the time zone, on the trading day of the newest 5-minute bar |
| Small charts | The 5-minute bars of that day, and the last of each hour of seven days |

- **What cannot be worked out is unknown**: never zero, never a guess.
- **A session is never foretold.** It comes from a bar that is there, so a holiday needs
  no calendar: without a bar, today has no session, and the page shows the last one. A
  market therefore shows as open only once its first bar is there.
- **A break** within a session counts as open. Hours that cannot be read are unknown.
- **Nothing says how fresh the data is.** The page marks an item as old only when asking
  for it has failed.
- **A gap measures nothing.** A day that has 5-minute bars and no daily one before the
  newest day leaves the previous close and the 52 weeks unknown, and the page then does
  not join the newest day to the history.

## What services do differently

| Seen | So |
| --- | --- |
| An unknown symbol: 404, or 200 with `"s": "error"`, or `{}`; `/history` may say `ok` with no bars | `/symbols` decides. Without a name in it, the instrument is listed without a price |
| An unknown symbol is described like a known one, and has no bars | The same |
| JSON is called `text/plain`, and who accepts only JSON is refused with 406 | Anything is accepted, and read as JSON |
| `type` in capitals | Read without regard to that |
| A daily bar at the exchange's midnight, not at midnight UTC | It is the same day |
| A resolution that is not listed is answered with another | Only listed ones are asked for |
| More bars than asked for | They are cut to `from` and `to` |
| A list with the same value in all rows may be a single value | Both are read |
| `{"status": "no_data"}` without `s` | An answer without `s` is a failure |
| The bar in progress is in the answer | It gives the price, and is left out of the charts |
| Bars twice or out of order | Refused |
| Few bars at once | A long history is asked for in pieces, backward from now, until a piece is empty |

UDF does not say whether prices are adjusted for splits. They are taken as adjusted.

## Inside

The adapter implements `Source`. The interface, the feed and the page know nothing of it.

One load of the prices needs bars that change at different speeds, so the adapter keeps
the parts and asks again only for those that are too old:

| Part | Asked for again after |
| --- | --- |
| What a symbol is | `refresh.symbols` |
| The 5-minute bars of eight days | `refresh.minutes`, and then only from the newest on; all of them after `refresh.days` |
| The daily bars of a year | `refresh.days`, and when there is a new trading day |

- With `/overview` it is one request for all instruments, after `refresh.minutes`.
- Without it, and with the times below, that is about 17 requests a minute for 17
  instruments, and 51 for the first load. The list waits for them, so a slow limit delays it.
- **A part that fails keeps its last value** and is asked for again at the next refresh.
  When it fails for every instrument, the source has failed.
  When only some fail, it is recorded once for each, and once when it works again.
- The whole history of one instrument is asked for when its page is opened, and not kept
  here. A service may give less than asked, so it is asked again for what is older until
  there is nothing. The page does not wait for that: it gets the first answer at once.

Reading the hours of a session and working out the values are functions without requests
or state.

## Configuration

```yaml
source:
  kind: udf
  options:
    base_url: https://data.example.test/udf
    token_env: MARKET_TOKEN # optional; sent as a bearer token
    days_per_request: 3650 # of a long daily history
    requests_at_once: 4
    requests_per_second: 5
    max_response_bytes: 16777216
    symbol_page: https://quotes.example.test/{symbol} # optional; the page links to it, with the name
    refresh: {symbols: 24h, minutes: 1m, days: 6h}
    overview: true # optional; whether the service has the extension
    symbols: # in the order to show; links contain the id
      - {id: aaa, symbol: AAA}
      - {id: bbb, symbol: BBB}
```

## Checking a service

```sh
go test ./internal/source/udf -run TestContract -v -service https://data.example.test/udf -symbols AAA,BBB
```

It holds [the contract](udf-contract.md) against a real service, with a few requests for
each symbol. `-token` gives its token. With `-overview` it also checks that the extension
says the same as the standard layer.

## What is left

`hub` is removed. `udf` and `sample` are then the only sources.
