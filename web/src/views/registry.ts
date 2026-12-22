import { elder } from "./elder";
import { price } from "./price";
import type { ViewDefinition } from "./types";

// The only list of views. The first is the default.
export const views: readonly [ViewDefinition, ...ViewDefinition[]] = [price, elder];

// viewFor is the view an address names, or the default.
export function viewFor(id: string | null): ViewDefinition {
  return views.find((v) => v.id === id) ?? views[0];
}
