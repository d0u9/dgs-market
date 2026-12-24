# The UDF contract

This is all that dgs-market and a service that gives it data know of each other. **Either
side may change everything behind it. The contract itself does not change**: not to suit
one service, nor one page. It is TradingView's
[UDF](https://www.tradingview.com/charting-library-docs/latest/connecting_data/UDF), and
of that only what every service has. A change needs the owner's permission given for that
change, and may only add something that a service can leave out.

How dgs-market uses it is in [udf.md](udf.md).

## Requests

Two, by GET, below one base address. With a token, each has
`Authorization: Bearer <token>`.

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

## What an answer promises

- **Nothing rather than something wrong.** What the service is not sure of is left out.
- **Daily bars have no hidden gap.** Where a trading day is missing or not sure, the
  answer ends before it, though later days are known.
- **An error is an error.** A service that cannot answer says so, and never gives an empty
  or a shortened answer in its place.

Not every service keeps these. dgs-market therefore checks what it can: a day with
5-minute bars and no daily one is a gap. Then there is no previous close, no change of
the day, and the chart does not join what lies on either side.

## Who may change what

| | Free to change |
| --- | --- |
| A service | Where its data comes from, its tables, its schedule, how it checks |
| dgs-market | What it works out, how it keeps and shows it |
| Neither | The two requests, their fields and what those mean |
