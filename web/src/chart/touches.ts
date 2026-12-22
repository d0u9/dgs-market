export const touchEvents = ["touchstart", "touchmove", "touchend", "touchcancel"] as const;

export interface Touches {
  touchstart: (e: TouchEvent) => void;
  touchmove: (e: TouchEvent) => void; // may refuse the page's own gesture
  touchend: (e: TouchEvent) => void;
  touchcancel: (e: TouchEvent) => void;
}

// watchTouches sees an element's touches before the chart library does.
// Returns what stops it.
export function watchTouches(el: HTMLElement, on: Touches): () => void {
  for (const n of touchEvents)
    el.addEventListener(n, on[n], { capture: true, passive: n !== "touchmove" });
  return () => {
    for (const n of touchEvents) el.removeEventListener(n, on[n], { capture: true });
  };
}
