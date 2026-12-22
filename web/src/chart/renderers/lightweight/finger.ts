import { type IChartApi, MismatchDirection } from "lightweight-charts";
import { watchTouches } from "../../touches";

const slack = 10; // px a finger may tremble before it drags
const hold = 150; // ms a finger rests before it reads values

// sideways says whether a finger's way so far is a drag of the chart, not a
// scroll of the page; null while it is too short to tell.
export function sideways(dx: number, dy: number): boolean | null {
  const [x, y] = [Math.abs(dx), Math.abs(dy)];
  return x + y < slack ? null : x >= y;
}

// crosshairAt puts the crosshair under a touch and returns its bar, or null
// where there is none, such as on the time axis.
function crosshairAt(chart: IChartApi, touch: Touch): number | null {
  const on = touch.target as Element;
  const pane = chart.panes().find((p) => p.getHTMLElement()?.contains(on));
  const series = pane?.getSeries()[0];
  if (!pane || !series) return null;
  // A touch on a turned chart is given relative to the pane it is on.
  const box = on.getBoundingClientRect();
  const y = Math.min(pane.getHeight() - 1, Math.max(0, touch.clientY - box.top));
  const scale = chart.timeScale();
  const found = scale.coordinateToLogical(touch.clientX - box.left);
  if (found === null) return null;
  // Beside the data, the nearest bar.
  const data =
    series.dataByIndex(found, MismatchDirection.NearestLeft) ??
    series.dataByIndex(found, MismatchDirection.NearestRight);
  const price = series.coordinateToPrice(y);
  if (!data || price === null) return null;
  chart.setCrosshairPosition(price, data.time, series);
  return scale.timeToIndex(data.time, false);
}

type State = "waiting" | "reading" | "dragging";

// oneFinger reads values with a tap or a short hold, and leaves drags to the
// library. The library's own hold takes longer, fails when the finger
// trembles, and moves the crosshair beside the finger. A drag it takes only
// within 27 degrees of level; here one nearer to level than to upright is.
// The crosshair stays when the finger leaves, until the chart is dragged.
export function oneFinger(
  el: HTMLElement,
  chart: IChartApi,
  onHover: (index: number | null) => void,
) {
  let state: State | null = null;
  let first: Touch | undefined;
  let last: Touch | undefined;
  let timer = 0;
  let shown = false;

  const show = () => {
    const bar = last ? crosshairAt(chart, last) : null;
    if (bar === null) return;
    shown = true;
    onHover(bar);
  };
  const clear = () => {
    if (!shown) return;
    shown = false;
    chart.clearCrosshairPosition();
    onHover(null);
  };
  const read = () => {
    state = "reading";
    // Stops the library's own hold, which would pull the crosshair back.
    last?.target.dispatchEvent(new TouchEvent("touchcancel"));
    show();
  };

  const down = (e: TouchEvent) => {
    clearTimeout(timer);
    first = last = e.touches[0];
    state = e.touches.length === 1 ? "waiting" : null;
    if (state) timer = window.setTimeout(read, hold);
    else clear();
  };
  const move = (e: TouchEvent) => {
    if (!state || state === "dragging" || !first) return;
    last = e.touches[0] ?? first;
    if (state === "reading") {
      e.stopPropagation();
      if (e.cancelable) e.preventDefault();
      show();
      return;
    }
    const level = sideways(last.clientX - first.clientX, last.clientY - first.clientY);
    if (level === null) {
      e.stopPropagation(); // the library would take it for a drag sooner
      return;
    }
    clearTimeout(timer);
    state = "dragging";
    if (level) clear();
    chart.applyOptions({ handleScroll: { vertTouchDrag: level } });
  };
  const up = () => {
    clearTimeout(timer);
    if (state === "waiting") show(); // a tap
    state = null;
  };
  const cancel = (e: TouchEvent) => {
    if (!e.isTrusted) return; // read's own
    clearTimeout(timer);
    state = null;
  };

  const stop = watchTouches(el, {
    touchstart: down,
    touchmove: move,
    touchend: up,
    touchcancel: cancel,
  });
  return { clear, stop };
}
