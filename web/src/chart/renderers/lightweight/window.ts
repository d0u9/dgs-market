export interface Range {
  from: number;
  to: number;
}

// Shown is a range that was set, and the index of the last bar at that time.
export interface Shown {
  range: Range;
  last: number;
}

const near = (a: number, b: number) => Math.abs(a - b) < 0.01;

// follow is the range to show once the data is next. A chart that nobody moved
// takes the new range. A moved one stays where it is, but one that shows the last
// bar goes on showing it. Fewer bars are other data, such as a new day.
export function follow(now: Range, set: Shown, next: Shown): Range {
  const moved = !near(now.from, set.range.from) || !near(now.to, set.range.to);
  if (!moved || next.last < set.last) return next.range;
  const added = now.to >= set.last ? next.last - set.last : 0;
  return { from: now.from + added, to: now.to + added };
}
