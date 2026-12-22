// isoDate is the date, YYYY-MM-DD, at an instant in a time zone.
export function isoDate(ms: number, timeZone: string): string {
  // Swedish writes dates this way.
  return new Intl.DateTimeFormat("sv-SE", { timeZone }).format(ms);
}

// moment is the date and the time of day, HH:MM, at an instant in a time zone.
export function moment(iso: string, timeZone: string, tag: string): string {
  const ms = Date.parse(iso);
  return `${isoDate(ms, timeZone)} ${clockIn(timeZone, tag)(ms)}`;
}

// clockIn writes the time of day, HH:MM, at instants in a time zone.
export function clockIn(timeZone: string, tag: string): (ms: number) => string {
  const opts = { timeZone, hour: "2-digit", minute: "2-digit", hourCycle: "h23" } as const;
  return new Intl.DateTimeFormat(tag, opts).format;
}

// dayIn writes the month and the day at instants in a time zone.
export function dayIn(timeZone: string, tag: string): (ms: number) => string {
  return new Intl.DateTimeFormat(tag, { timeZone, month: "short", day: "numeric" }).format;
}

// A date without a time is counted with in UTC: dayAt reads one, dayOf writes it.
export const dayAt = (day: string) => new Date(`${day}T00:00:00Z`);
export const dayOf = (t: Date) => t.toISOString().slice(0, 10);
