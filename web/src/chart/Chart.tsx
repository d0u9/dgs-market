import "./chart.css";
import { type ReactNode, useEffect, useRef, useState } from "react";
import type { Text } from "../text/en";
import type { ChartHandle, ChartSpec, Hover, Theme } from "./types";

// The one line that names the renderer: replacing the chart library is a
// new adapter and this import.
const load = () => import("./renderers/lightweight/renderer");

// themeOf reads the chart's colours from the CSS variables in force at el.
function themeOf(el: Element): Theme {
  const css = getComputedStyle(el);
  return (color) => css.getPropertyValue(`--chart-${color}`).trim();
}

interface Props {
  spec: ChartSpec; // memoise it: every new one is drawn again
  inside?: boolean; // price labels on the plot: a narrow screen has no room beside it
  onHover: (at: Hover | null) => void; // must be stable
  text: Text;
  children?: ReactNode; // lies over the plot, from the same corner as a Hover
}

// Chart draws a spec with the chart library, loaded when first needed.
export function Chart({ spec, inside = false, onHover, text, children }: Props) {
  const el = useRef<HTMLDivElement>(null);
  const handle = useRef<ChartHandle | null>(null);
  const latest = useRef({ spec, inside });
  const [failed, setFailed] = useState(false);
  latest.current = { spec, inside };

  useEffect(() => {
    const host = el.current;
    if (!host) return;
    let gone = false;
    const draw = () => {
      const { spec, inside } = latest.current;
      handle.current?.update(spec, themeOf(host), inside);
    };
    const dark = matchMedia("(prefers-color-scheme: dark)");
    dark.addEventListener("change", draw);
    load()
      .then(({ renderer }) => {
        if (gone) return;
        handle.current = renderer.mount(host, onHover);
        draw();
      })
      .catch(() => setFailed(true));
    return () => {
      gone = true;
      dark.removeEventListener("change", draw);
      handle.current?.destroy();
      handle.current = null;
    };
  }, [onHover]);

  useEffect(() => {
    if (el.current) handle.current?.update(spec, themeOf(el.current), inside);
  }, [spec, inside]);

  if (failed) {
    return (
      <p role="status" className="alarm">
        {text.chart.failed}
      </p>
    );
  }
  return (
    <div className="lib-chart">
      <div className="lib-chart-plot" ref={el} aria-hidden="true" />
      <a
        className="lib-chart-by"
        href="https://www.tradingview.com/"
        target="_blank"
        rel="noreferrer"
      >
        {text.chart.by}
      </a>
      {children}
    </div>
  );
}
