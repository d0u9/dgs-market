// sizeUnturned is a box's size before a quarter turn, given its size on the
// screen and its size in the layout, which a turn does not change.
export function sizeUnturned(
  shown: { width: number; height: number },
  layout: { width: number; height: number },
) {
  const turned = Math.abs(shown.width - layout.height) < Math.abs(shown.width - layout.width);
  return turned ? layout : null;
}

// keepSharp gives every canvas of a turned chart enough pixels. Where a
// browser cannot report a canvas's device pixels (Safari), the library works
// them out from its box on the screen, whose sides a quarter turn swaps. The
// chart then blurs along the time axis. Returns what stops it.
export function keepSharp(el: HTMLElement): () => void {
  const seen = new WeakSet<HTMLCanvasElement>();
  const fix = () => {
    for (const c of el.querySelectorAll("canvas")) {
      if (seen.has(c)) continue;
      seen.add(c);
      c.getClientRects = () => {
        const rects = HTMLCanvasElement.prototype.getClientRects.call(c);
        const layout = { width: c.offsetWidth, height: c.offsetHeight };
        const size = rects[0] && sizeUnturned(rects[0], layout);
        if (!size) return rects;
        return [new DOMRect(0, 0, size.width, size.height)] as unknown as DOMRectList;
      };
    }
  };
  fix();
  // The library adds canvases with each pane, and sizes them again later.
  const added = new MutationObserver(fix);
  added.observe(el, { childList: true, subtree: true });
  return () => added.disconnect();
}
