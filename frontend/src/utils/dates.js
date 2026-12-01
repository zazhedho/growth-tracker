export const formatNumber = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });
export const formatDate = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeZone: "UTC" });

export function todayIn(timeZone, now = new Date()) {
  const calendar = new Intl.DateTimeFormat("en", {
    timeZone, year: "numeric", month: "2-digit", day: "2-digit",
  });
  const date = Object.fromEntries(calendar.formatToParts(now).map(({ type, value }) => [type, value]));
  return `${date.year}-${date.month}-${date.day}`;
}

export function dateValue(value) {
  return value.slice(0, 10);
}

export function ageInMonths(birth, measured) {
  const from = new Date(dateValue(birth) + "T00:00:00Z");
  const to = new Date(dateValue(measured) + "T00:00:00Z");
  const anchor = (offset) => {
    const target = new Date(from);
    target.setUTCDate(1);
    target.setUTCMonth(target.getUTCMonth() + offset);
    const end = new Date(target);
    end.setUTCMonth(end.getUTCMonth() + 1, 0);
    target.setUTCDate(Math.min(from.getUTCDate(), end.getUTCDate()));
    return target;
  };
  let months = (to.getUTCFullYear() - from.getUTCFullYear()) * 12 + to.getUTCMonth() - from.getUTCMonth();
  if (anchor(months) > to) months--;
  const start = anchor(months);
  return months + (to - start) / (anchor(months + 1) - start);
}
