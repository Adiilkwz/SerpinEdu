// Names of all time zones, e.g. "Asia/Almaty". The zone of the browser is always in the list.
export function timeZones(browserZone: string): string[] {
  return [...new Set([...Intl.supportedValuesOf("timeZone"), browserZone])].sort();
}

// "Asia/Almaty" → "UTC+05:00"
export function utcOffset(timeZone: string): string {
  const parts = new Intl.DateTimeFormat("en", { timeZone, timeZoneName: "longOffset" }).formatToParts();
  const name = parts.find((part) => part.type === "timeZoneName")?.value ?? "";
  return name.replace("GMT", "UTC");
}
