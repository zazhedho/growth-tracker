import { dateValue, formatAge } from "./dates.js";

const statuses = {
  belum_waktunya: { label: "Belum waktunya", icon: "clock", tone: "waiting" },
  sudah_bisa: { label: "Sudah bisa", icon: "calendar", tone: "ready" },
  terlambat: { label: "Terlambat", icon: "attention", tone: "late" },
  lewat_batas: { label: "Lewat batas", icon: "cross", tone: "expired" },
  sudah: { label: "Sudah", icon: "check", tone: "done" },
  tidak_diperlukan: { label: "Tidak diperlukan", icon: "minus", tone: "waiting" },
};

const units = { day: "hari", week: "minggu", month: "bulan", year: "tahun" };
const dayMs = 86400000;

export function statusMeta(status) {
  return statuses[status];
}

export function ageLabel({ value, unit, kind = "age" }) {
  if (kind === "age" && value === 0) return "saat lahir";
  const prefix = { age: "usia ", interval: "", repeat: "setiap " }[kind];
  return prefix + value + " " + units[unit];
}

function elapsedDays(birth, date) {
  return (Date.parse(date) - Date.parse(dateValue(birth))) / dayMs;
}

export function doseTiming(dose, birth) {
  if (dose.awaiting_dose > 0) return "Setelah dosis " + dose.awaiting_dose;
  if (dose.is_optional) return "Dosis opsional";
  if (dose.label === "Yearly") return ageLabel({ value: 1, unit: "year", kind: "repeat" });
  if (dose.label === "Ty (repeat)" || (dose.vaccine_code === "typhoid" && dose.occurrence > 1)) {
    return ageLabel({ value: 3, unit: "year", kind: "repeat" });
  }
  if (!dose.due_on) return "";
  const days = elapsedDays(birth, dose.due_on);
  if (days === 0) return ageLabel({ value: 0, unit: "day" });
  if (days % 365 === 0) return ageLabel({ value: days / 365, unit: "year" });
  if (days % 30 === 0) return ageLabel({ value: days / 30, unit: "month" });
  if (days < 60 && days % 7 === 0) return ageLabel({ value: days / 7, unit: "week" });
  return "usia " + formatAge(birth, dose.due_on);
}

export function doseLabel(dose) {
  return { Yearly: "Pengulangan tahunan", "Ty (repeat)": "Tifoid (ulangan)" }[dose.label] ?? dose.label;
}

export function combinationOptions(view, vaccine) {
  return (view.combinations ?? []).filter((option) => !vaccine || option.components.includes(vaccine));
}

const hexSeries = "dtpa-2-4-6";
const hexIPVDoses = [
  { vaccine_code: "ipv", dose_number: 3, occurrence: 1, label: "IPV-3" },
  { vaccine_code: "ipv", dose_number: 4, occurrence: 1, label: "IPV-4 (booster)" },
];

function combinationRows(view, doses, combination, vaccine) {
  const options = view.series_options?.[vaccine] ?? [];
  if (combination !== "heksavalen" || !options.some(({ code }) => code === hexSeries)) return { doses };
  // The API projects only the default IPV rows until Heksavalen locks the series.
  if (vaccine === "ipv" && doses.length > 0) {
    const extra = hexIPVDoses.map((dose) => ({ ...dose, status: doses[0].status }));
    return { doses: [...doses, ...extra], hex: true };
  }
  return { doses, hex: true };
}

function cutoffDays(dose, product) {
  const { vaccine_code: vaccine, dose_number: number, series_code: series } = dose;
  if (vaccine === "hb" && number === 0) return 30;
  if (vaccine === "dtp" && number === 5) return 10 * 365;
  if (vaccine === "dtp" && number === 6) return Infinity;
  if (vaccine === "varicella" && (number > 1 || (product || series) === "sinovax")) return Infinity;
  return { hb: 18 * 365, dtp: 5 * 365, hib: 6 * 365, "mr-mmr": 18 * 365, varicella: 18 * 365 }[vaccine] ?? Infinity;
}

function eligible(dose, birth, given, product, hex) {
  if (dose.record || dose.status === "tidak_diperlukan") return false;
  if (dose.vaccine_code === "varicella" && dose.dose_number > 1 && product) return false;
  const age = elapsedDays(birth, given);
  const cutoff = cutoffDays(dose, product);
  if (!(age >= 0 && age < cutoff)) return false;
  if (cutoff === Infinity && dose.status === "lewat_batas") return false;
  const hexMonth = hex ? [0, 2, 4, 6, 18][dose.dose_number] : undefined;
  if (hexMonth !== undefined) return age >= hexMonth * 30;
  if (dose.due_on) return dose.due_on <= given;
  return dose.is_optional && dose.awaiting_dose === 0;
}

function inRecordOrder(candidate, doses, given) {
  return doses.every(({ record, dose_number, occurrence }) => {
    if (!record) return true;
    const order = candidate.dose_number - dose_number || candidate.occurrence - occurrence;
    return Math.sign(order) * given.localeCompare(record.given_on) >= 0;
  });
}

export function combinationDoses(view, combination, birth, given, product = "") {
  const rows = view.bands.flatMap(({ doses }) => doses);
  const selected = [];
  for (const vaccine of combination.components) {
    const doses = rows.filter((dose) => dose.vaccine_code === vaccine);
    if (!product && doses.some((dose) => dose.requires_series_choice)) return [];
    const projected = combinationRows(view, doses, combination.code, vaccine);
    const next = projected.doses.toSorted((a, b) => a.dose_number - b.dose_number || a.occurrence - b.occurrence)
      .find((dose) => eligible(dose, birth, given, product, Boolean(projected.hex)));
    if (!next) continue;
    if (!inRecordOrder(next, doses, given)) return [];
    selected.push(next);
  }
  return selected;
}
