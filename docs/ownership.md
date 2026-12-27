# Ownership

Look here before writing a helper, a loop or a type. A second caller of
something without a row adds the row and its owner in the same change.

| To do | Use | Not |
| --- | --- | --- |
| Get market data | `market.Source` | A request to a producer elsewhere |
| Choose the source | `source.New` | A switch on its name |
| Build quotes | `market.NewQuotes` | Checks in an adapter or the page |
| Build lines | `market.NewLines` | Checks in an adapter or the page |
| Build bars | `market.NewBars` | Checks in an adapter or the page |
| Read what a source sent as JSON | `market.Decode` | `json.Unmarshal` in an adapter: its errors quote what was sent |
| Check an instrument's id | `market.ParseID` | Another pattern |
| Load, refresh, retry or keep data | `feed.Feed` | A timer or cache elsewhere |
| Follow data | `feed.Feed.Follow` | Reading the feed's topics |
| Judge that a value is stale | `market.clock.stale` | Comparing times elsewhere |
| Say what a page can follow | `app.topicKinds` | Topic names in other modules |
| Write to a stream | `syncserver.New` | A second streaming handler |
| Check a request's host | `httpserver.New` | Checks in a handler |
| Say how the page's data is as a whole | `web/src/health.ts` | Reading `trusted` or the link in a component |
| Read the configuration | `app.loadSettings` | Reading the file or a default elsewhere |
| Read a section of the file | `config.Load` | Parsing YAML elsewhere |
| Check a module's settings, here the feed's | `feed.Options.Check` | Checks in `internal/config` |
| Say what is a currency | `market.IsCurrency` | Another pattern |
| Say what is a category | `market.Category.Known` | Another list |
| Say what is a link to a page | `market.IsWebPage` | A look at its prefix |
| Build the logger | `app.newLogger` | A handler elsewhere |
| Compute from quotes and bars | `web/src/market/` | Arithmetic in a component |
| Write a price, change or volume | `web/src/market/format.ts` | `toLocaleString` in a component |
| Add a way to look at an instrument | `web/src/views/registry.ts` | A switch on the view |
| Turn a date or an instant into text | `web/src/market/time.ts` | `toISOString` elsewhere |
| Find an instrument's small line | `web/src/market/line.ts` | A search in a component |
| Join a small line and the price now | `web/src/market/line.ts` | Adding a point in a component |
| Choose the page's language | `web/src/language.ts` | `navigator.language` or storage elsewhere |
| Put values into a catalog's text | `web/src/text/locale.ts` | `replace` in a component |
| Mark on the page what is wrong | `web/src/app.css` | A look for a failure other than its class `alarm` |
| Read or write the page's address | `web/src/route.ts` | `location.hash` elsewhere |
| Say which colour a rise has | `app.pageOptions.style` | A colour for up or down in the page |
| See touches before the chart library | `web/src/chart/touches.ts` | `addEventListener` for touches in a renderer |
| Publish an image, or say its major version | `.github/workflows/image.yml` | A push by hand |
| Move the crosshair, or say where it is | `web/src/chart/renderers/lightweight/crosshair.ts` | The library's crosshair calls elsewhere |
| Draw a chart | `web/src/chart/` | The chart library elsewhere |
