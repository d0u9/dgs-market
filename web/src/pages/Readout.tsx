import { useLayoutEffect, useRef, useState } from "react";
import { Chart } from "../chart/Chart";
import type { Hover } from "../chart/types";
import type { Locale } from "../text/locale";
import type { Reading } from "../views/types";
import type { Picture } from "./drawing";
import { placeByPointer, placeInCorner } from "./place";
import { Stale } from "./Summary";

interface Props {
  picture: Picture;
  unfinished: boolean; // the last bar
  locale: Locale;
}

const labelClass = (r: Reading) => (r.color ? `c-${r.color}` : "muted");

function Unfinished({ locale }: Pick<Props, "locale">) {
  return <span className="ins-unfinished">{locale.text.market.unfinished}</span>;
}

// Readout is the values of the last bar. stale is the chart's; the price says
// so itself.
export function Readout({ picture, unfinished, stale, locale }: Props & { stale: boolean }) {
  const last = picture.spec.times.length - 1;
  return (
    <div className="ins-readout">
      <span>{picture.title(last)}</span>
      <Stale stale={stale} locale={locale} />
      {unfinished && <Unfinished locale={locale} />}
      {picture.readings(last).map((r) => (
        <span key={r.label}>
          <span className={labelClass(r)}>{r.label}</span> {r.value}
        </span>
      ))}
    </div>
  );
}

// Plot is the chart with the values under its crosshair. It alone knows where
// the crosshair is, so that a move draws nothing else again.
export function Plot({ phone, ...props }: Props & { phone: boolean }) {
  const { picture, locale } = props;
  const [at, setAt] = useState<Hover | null>(null);
  return (
    <Chart spec={picture.spec} inside={phone} onHover={setAt} text={locale.text}>
      {/* A new picture may have fewer bars, until the chart reports again. */}
      {at && at.index < picture.spec.times.length && <HoverBox {...props} at={at} phone={phone} />}
    </Chart>
  );
}

// HoverBox is the values of the bar under the crosshair, by the pointer or,
// on a phone, in a corner away from the finger.
export function HoverBox(props: Props & { at: Hover; phone: boolean }) {
  const { picture, unfinished, locale, at, phone } = props;
  const el = useRef<HTMLDivElement>(null);
  // After every drawing: the values change the box's size.
  useLayoutEffect(() => {
    const box = el.current;
    const plot = box?.parentElement;
    if (!box || !plot) return;
    const place = phone ? placeInCorner : placeByPointer;
    // Sizes of the layout, which a turn of the chart does not change.
    const { left, top } = place(
      at,
      { width: box.offsetWidth, height: box.offsetHeight },
      { width: plot.clientWidth, height: plot.clientHeight },
    );
    box.style.left = `${left}px`;
    box.style.top = `${top}px`;
  });
  return (
    <div className="ins-hover" ref={el} aria-hidden="true">
      <div className="ins-hover-title">
        {picture.title(at.index)}{" "}
        {unfinished && at.index === picture.spec.times.length - 1 && <Unfinished locale={locale} />}
      </div>
      {picture.readings(at.index).map((r) => (
        <div key={r.label}>
          <span className={labelClass(r)}>{r.label}</span>
          <span className="ins-hover-value">{r.value}</span>
        </div>
      ))}
    </div>
  );
}
