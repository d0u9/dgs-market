import type { Copy, LinkState } from "@d0u9/keepsync";

// Health is what a page says about its data as a whole. Whether one instrument
// is old is said by the instrument.
export type Health =
  | "good"
  | "loading" // nothing to show yet
  | "disconnected" // the server cannot be reached
  | "refused" // the server does not want this page; trying again will not help
  | "failing"; // the server cannot get the data

export function healthOf(copy: Copy<unknown>, link: LinkState): Health {
  if (link.status === "stopped") return "refused";
  if (copy.trusted) return "good";
  if (copy.problem) return "failing";
  if (copy.value === undefined && link.failures === 0) return "loading";
  return "disconnected";
}
