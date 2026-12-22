import { useSyncExternalStore } from "react";

// Route is where the hash points: the list, or one instrument with a view,
// null for the default one. Links hold only this project's ids.
export type Route = { page: "list" } | { page: "instrument"; id: string; view: string | null };

export const listHref = "#/";

// parseRoute reads a hash such as #/aaa/elder. Anything else is the list. Which
// ids exist is known by the server.
export function parseRoute(hash: string): Route {
  const m = /^#\/([^/]+)(?:\/([^/]+))?$/.exec(hash);
  return m?.[1] ? { page: "instrument", id: m[1], view: m[2] ?? null } : { page: "list" };
}

export function instrumentHref(id: string, view?: string): string {
  return `#/${id}${view ? `/${view}` : ""}`;
}

const subscribe = (listener: () => void) => {
  window.addEventListener("hashchange", listener);
  return () => window.removeEventListener("hashchange", listener);
};

export function useRoute(): Route {
  return parseRoute(useSyncExternalStore(subscribe, () => location.hash));
}
