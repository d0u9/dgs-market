import { type Range, ranges } from "../market/range";
import { instrumentHref } from "../route";
import type { Locale } from "../text/locale";
import { averages, emaLabel } from "../views/parts";
import { views } from "../views/registry";
import type { Overlay, Overlays, Style, ViewDefinition } from "../views/types";
import { isIntraday } from "./drawing";
import { Segmented } from "./Segmented";
import { Switch } from "./Switch";

// Settings is what the page's controls say. Each view keeps its own
// overlays; the rest is shared, so switching views keeps the period.
export interface Settings {
  range: Range;
  weekly: boolean;
  style: Style;
  overlays: Readonly<Record<string, Overlays>>; // by view id, once changed
}

interface Props {
  id: string;
  view: ViewDefinition;
  settings: Settings; // with the range the view can show
  hasBars: boolean;
  hasCandles: boolean;
  onChange: (change: Partial<Settings>) => void;
  locale: Locale;
}

// Controls shows only what the instrument, view and range can use.
export function Controls(props: Props) {
  const { id, view, settings, hasBars, hasCandles, onChange, locale } = props;
  const { text } = locale;
  const { range, weekly, style } = settings;
  const line = isIntraday(range); // a plain price line: nothing to switch
  const overlays = settings.overlays[view.id] ?? view.defaults;
  const toggle = (o: Overlay) =>
    onChange({ overlays: { ...settings.overlays, [view.id]: { ...overlays, [o]: !overlays[o] } } });
  const switches = [
    ...averages.map((a) => ({ id: a.id, label: emaLabel(a.n, text) })),
    { id: "histogram", label: text.market.histogramSwitch } as const,
  ];
  return (
    <div className="ins-controls">
      <nav className="ins-views">
        {views.map((v) => (
          <a
            key={v.id}
            href={instrumentHref(id, v.id)}
            aria-current={v === view ? "page" : undefined}
          >
            {v.label(text)}
          </a>
        ))}
      </nav>
      {!line && (
        <>
          {hasCandles && (
            <Segmented<Style>
              options={["candles", "line"]}
              value={style}
              onPick={(s) => onChange({ style: s })}
              label={(s) => text.market[s]}
            />
          )}
          {switches.map((s) => (
            <Switch key={s.id} label={s.label} on={overlays[s.id]} onToggle={() => toggle(s.id)} />
          ))}
        </>
      )}
      <span className="ins-fill" />
      {!line && (
        <Segmented<"daily" | "weekly">
          options={["daily", "weekly"]}
          value={weekly ? "weekly" : "daily"}
          onPick={(p) => onChange({ weekly: p === "weekly" })}
          label={(p) => text.market[p]}
        />
      )}
      <Segmented<Range>
        options={ranges.filter((r) => (isIntraday(r) ? view.intraday : hasBars))}
        value={range}
        onPick={(r) => onChange({ range: r })}
        label={(r) => text.market.ranges[r]}
      />
    </div>
  );
}
