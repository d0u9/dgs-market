import "./chart.css";
import {
  at,
  type Domain,
  domain,
  type Point,
  resample,
  segments,
  smoothPath,
  straightPath,
} from "./scale";

export interface LineChartProps {
  points: readonly Point[];
  base?: number; // a dashed reference line, such as the previous close
  exact?: boolean; // every point as it is, instead of a thinned, smooth curve
  span?: readonly [number, number]; // the time the plot covers; ignored unless every point is within it
  className?: string;
}

// A smooth line reaches the plot as at most this many points, whatever its
// range: a curve without each day's spikes, the same for every range.
const linePoints = 24;
const margin = 4; // percent of the plot height left above and below the line

// LineChart draws a small line and its reference in SVG. No chart library is
// needed for that.
export function LineChart({ points, base, exact = false, span, className = "" }: LineChartProps) {
  const known = domain([points], base === undefined ? [] : [base]);
  if (!known) return <div className={`chart ${className}`} aria-hidden="true" />;
  // A span that leaves points out, such as the next session's before it opens,
  // would draw them outside the plot.
  const covers = span && span[0] <= known.x[0] && known.x[1] <= span[1];
  const d: Domain = covers ? { ...known, x: span } : known;
  const y = (v: number) => margin + (100 - 2 * margin) * (1 - at(v, d.y) / 100);
  const path = (run: readonly (readonly [number, number])[]) => {
    const place = ([px, py]: readonly [number, number]) => [at(px, d.x), y(py)] as const;
    return exact ? straightPath(run.map(place)) : smoothPath(resample(run, linePoints).map(place));
  };
  return (
    <div className={`chart ${className}`} aria-hidden="true">
      <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
        {base !== undefined && (
          <line className="chart-base" x1="0" x2="100" y1={y(base)} y2={y(base)} />
        )}
        {segments(points).map((run) => (
          <path key={run[0]?.[0]} d={path(run)} />
        ))}
      </svg>
    </div>
  );
}
