import { type RefObject, useEffect } from "react";
import { touchEvents } from "../chart/touches";

const upright = "(orientation: portrait)";
const mouse = ["mouseenter", "mousemove", "mousedown", "mouseup", "mouseleave"] as const;

interface Spot {
  clientX: number;
  clientY: number;
}

// unturned is where a point on a box turned a quarter clockwise lies on the
// box before the turn, measured from the turned box's corner: that is how a
// chart reads a position.
export function unturned(p: Spot, box: Pick<DOMRect, "left" | "top" | "right">): Spot {
  return {
    clientX: box.left + p.clientY - box.top,
    clientY: box.top + box.right - p.clientX,
  };
}

function copy(e: Event, target: Element): Event {
  const box = target.getBoundingClientRect();
  const init = { bubbles: e.bubbles, cancelable: e.cancelable, view: window };
  if (e instanceof MouseEvent) {
    const { button, buttons } = e;
    return new MouseEvent(e.type, { ...init, button, buttons, ...unturned(e, box) });
  }
  const turn = (list: TouchList) =>
    Array.from(list, (t) => {
      const { clientX, clientY } = unturned(t, box);
      const { identifier, target: on } = t;
      const at = { clientX, clientY, pageX: clientX, pageY: clientY };
      return new Touch({ identifier, target: on, ...at, screenX: clientX, screenY: clientY });
    });
  const { touches, targetTouches, changedTouches } = e as TouchEvent;
  return new TouchEvent(e.type, {
    ...init,
    touches: turn(touches),
    targetTouches: turn(targetTouches),
    changedTouches: turn(changedTouches),
  });
}

// useTurnedInput hands a chart its touches as if it were not turned. On a
// phone held upright the full-screen chart is turned by CSS, and the chart
// library takes positions from the screen.
export function useTurnedInput(host: RefObject<HTMLElement | null>, full: boolean) {
  useEffect(() => {
    const el = host.current;
    if (!full || !el) return;
    const sent = new WeakSet<Event>();
    const pass = (e: Event) => {
      const target = e.target as Element;
      if (sent.has(e) || !target.closest(".lib-chart-plot") || !matchMedia(upright).matches) return;
      e.stopImmediatePropagation();
      const turned = copy(e, target);
      sent.add(turned);
      if (!target.dispatchEvent(turned)) e.preventDefault();
    };
    const opts = { capture: true, passive: false };
    for (const n of [...touchEvents, ...mouse]) el.addEventListener(n, pass, opts);
    return () => {
      for (const n of [...touchEvents, ...mouse]) el.removeEventListener(n, pass, opts);
    };
  }, [host, full]);
}
