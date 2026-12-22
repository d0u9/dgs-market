import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { LineChart } from "./LineChart";
import type { Point } from "./scale";

const path = (chart: React.ReactElement) =>
  renderToStaticMarkup(chart).match(/<path d="([^"]+)"/)?.[1] ?? "";

test("a line fills its span, and stays in the plot when the span is the next session's", () => {
  const points: Point[] = [
    [10, 1],
    [20, 2],
    [30, 3],
  ];
  const xs = (span: [number, number]) =>
    Array.from(
      path(<LineChart exact points={points} span={span} />).matchAll(/[ML]([-\d.]+),/g),
      (m) => Number(m[1]),
    );
  expect(xs([10, 50])).toEqual([0, 25, 50]);
  expect(xs([40, 80])).toEqual([0, 50, 100]);
});

test("a smooth line is thinned, an exact one has every point", () => {
  const points = Array.from({ length: 100 }, (_, i): Point => [i, i % 2]);
  expect(path(<LineChart exact points={points} />).match(/[ML]/g)).toHaveLength(100);
  expect(path(<LineChart points={points} />).match(/[MLQ]/g)).toHaveLength(24);
});

test("nothing to draw leaves an empty plot", () => {
  expect(renderToStaticMarkup(<LineChart points={[]} base={1} />)).not.toContain("svg");
});
