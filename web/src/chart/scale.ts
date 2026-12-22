// A point is x (milliseconds) and y; a null y is a gap.
export type Point = readonly [number, number | null];

export interface Domain {
  x: readonly [number, number];
  y: readonly [number, number];
}

// domain spans every known point and any extra y values (a baseline).
export function domain(
  series: readonly (readonly Point[])[],
  extraY: readonly number[] = [],
): Domain | null {
  const known = series.flat().filter((p): p is readonly [number, number] => p[1] !== null);
  if (known.length < 2) return null;
  const xs = known.map((p) => p[0]);
  const ys = [...known.map((p) => p[1]), ...extraY];
  return { x: [Math.min(...xs), Math.max(...xs)], y: [Math.min(...ys), Math.max(...ys)] };
}

// at places a value in [0, 100] across its range; a flat range sits in the middle.
export function at(v: number, [lo, hi]: readonly [number, number]): number {
  return hi === lo ? 50 : ((v - lo) / (hi - lo)) * 100;
}

// segments splits a series at gaps into runs of known points.
export function segments(points: readonly Point[]): (readonly [number, number])[][] {
  const runs: (readonly [number, number])[][] = [[]];
  for (const [x, y] of points) {
    if (y === null) runs.push([]);
    else runs[runs.length - 1]?.push([x, y]);
  }
  return runs.filter((r) => r.length > 1);
}

// resample maps a run onto at most n points: the run's time span is cut into
// equal slices and each slice becomes the mean of its points, so every range
// (a day of minutes, a year of days) reaches the chart at the same density.
// The first and last points are kept as they are; a shorter run is unchanged.
export function resample(
  run: readonly (readonly [number, number])[],
  n: number,
): (readonly [number, number])[] {
  const first = run[0],
    last = run[run.length - 1];
  if (run.length <= n || !first || !last) return [...run];
  const slices = n - 2,
    span = last[0] - first[0];
  const sums = Array.from({ length: slices }, () => ({ x: 0, y: 0, c: 0 }));
  for (const [x, y] of run.slice(1, -1)) {
    const s = sums[Math.min(slices - 1, Math.floor(((x - first[0]) / span) * slices))];
    if (s) {
      s.x += x;
      s.y += y;
      s.c += 1;
    }
  }
  const mid = sums.filter((s) => s.c > 0).map((s) => [s.x / s.c, s.y / s.c] as const);
  return [first, ...mid, last];
}

// straightPath joins a run's points as they are.
export function straightPath(pts: readonly (readonly [number, number])[]): string {
  return pts.map(([x, y], i) => `${i ? "L" : "M"}${x.toFixed(2)},${y.toFixed(2)}`).join(" ");
}

// smoothPath draws a run as an SVG path of quadratic curves through the
// midpoints between points: rounded corners that never pass outside them.
export function smoothPath(pts: readonly (readonly [number, number])[]): string {
  const f = (v: number) => v.toFixed(2);
  const [first, ...rest] = pts;
  if (!first) return "";
  let d = `M${f(first[0])},${f(first[1])}`;
  rest.forEach((p, i) => {
    const next = rest[i + 1];
    d += next
      ? ` Q${f(p[0])},${f(p[1])} ${f((p[0] + next[0]) / 2)},${f((p[1] + next[1]) / 2)}`
      : ` L${f(p[0])},${f(p[1])}`;
  });
  return d;
}

// ticks are the round values within a range, at most max of them.
export function ticks([lo, hi]: readonly [number, number], max: number): number[] {
  if (!(hi > lo) || max < 1) return [];
  const power = 10 ** Math.floor(Math.log10((hi - lo) / max));
  const counted = [1, 2, 5, 10, 20].map((n) => {
    const step = n * power;
    const first = Math.ceil(lo / step);
    return Array.from({ length: Math.floor(hi / step) - first + 1 }, (_, i) => (first + i) * step);
  });
  return counted.find((t) => t.length <= max) ?? [];
}
