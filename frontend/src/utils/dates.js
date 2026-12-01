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

const dayMs = 86400000;
const formatBirth = new Intl.DateTimeFormat("id-ID", {
  weekday: "long", day: "numeric", month: "short", year: "numeric", timeZone: "UTC",
});

function wholeMonths(birth, measured) {
  const from = new Date(dateValue(birth) + "T00:00:00Z");
  const to = new Date(dateValue(measured) + "T00:00:00Z");
  // Monthly anniversaries clamp to the last day of shorter months.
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
  return { months, to, start: anchor(months), next: anchor(months + 1) };
}

export function ageInMonths(birth, measured) {
  const { months, to, start, next } = wholeMonths(birth, measured);
  return months + (to - start) / (next - start);
}

export function formatAge(birth, today, { short = false } = {}) {
  const { months, to, start } = wholeMonths(birth, today);
  const days = Math.round((to - start) / dayMs);
  const units = short ? ["thn", "bln", "mgg", "hr"] : ["tahun", "bulan", "minggu", "hari"];
  const parts = [Math.floor(months / 12), months % 12, Math.floor(days / 7), days % 7]
    .map((value, i) => [value, units[i]]).filter(([value]) => value > 0)
    .map(([value, unit]) => `${value} ${unit}`);
  if (!parts.length) return "Baru lahir";
  return (short ? parts.slice(0, 2) : parts).join(" ");
}

export function formatBirthDate(value) {
  return formatBirth.format(new Date(dateValue(value) + "T00:00:00Z"));
}
