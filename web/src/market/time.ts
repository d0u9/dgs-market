// isoDate is the date, YYYY-MM-DD, at an instant in a time zone.
export function isoDate(ms: number, timeZone: string): string {
  // Swedish writes dates this way.
  return new Intl.DateTimeFormat("sv-SE", { timeZone }).format(ms);
}

// moment is the date and the time of day, HH:MM, at an instant in a time zone.
export function moment(iso: string, timeZone: string, tag: string): string {
  const clock = new Date(iso).toLocaleTimeString(tag, {
    timeZone,
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  return `${isoDate(Date.parse(iso), timeZone)} ${clock}`;
}
