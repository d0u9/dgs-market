import { useEffect } from "react";

// useNoPageZoom keeps two fingers for the chart, wherever on the page they
// land. Safari zooms the page or shows its tabs with them even where
// touch-action forbids it, unless each step is refused.
export function useNoPageZoom(on: boolean) {
  useEffect(() => {
    if (!on) return;
    const refuse = (e: Event) => {
      const one = e instanceof TouchEvent && e.touches.length < 2;
      if (!one && e.cancelable) e.preventDefault();
    };
    const opts = { capture: true, passive: false };
    const events = ["touchstart", "touchmove", "gesturestart", "gesturechange"];
    for (const n of events) document.addEventListener(n, refuse, opts);
    return () => {
      for (const n of events) document.removeEventListener(n, refuse, opts);
    };
  }, [on]);
}
