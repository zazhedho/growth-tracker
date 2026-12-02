import { ageInMonths } from "./dates.js";

export const metrics = {
  weight_kg: { label: "Berat badan", tab: "Berat", unit: "kg", max: 60 },
  length_cm: { label: "Panjang badan", tab: "Panjang", unit: "cm", max: 150 },
  head_cm: { label: "Lingkar kepala", tab: "Kepala", unit: "cm", max: 100 },
};

export const measurementHistoryPreviewSize = 5;

export function visibleMeasurementHistory(records, expanded) {
  const newestFirst = records.toSorted((a, b) => b.measured_on.localeCompare(a.measured_on) || b.id.localeCompare(a.id));
  return expanded ? newestFirst : newestFirst.slice(0, measurementHistoryPreviewSize);
}

export function growthNote(child, record, curves) {
  if (!record || !curves) return null;
  const metric = Object.keys(metrics).find((key) => Number.isFinite(record[key]));
  const standard = curves[child.sex]?.[metric];
  const age = ageInMonths(child.birth_date, record.measured_on);
  const start = standard?.[Math.floor(age)];
  const end = standard?.[Math.ceil(age)];
  if (!start || !end) return null;

  const fraction = age % 1;
  const [lower, median, upper] = start.map((value, index) => value + fraction * (end[index] - value));
  const reading = record[metric];
  const subject = `${metric === "weight_kg" ? "Berat" : metrics[metric].label} ${child.name}`;
  if (reading < lower || reading > upper) {
    const position = reading < lower ? "di bawah garis −2 SD" : "di atas garis +2 SD";
    return `${subject} ${position} WHO. Bisa dibahas dengan tenaga kesehatan.`;
  }
  const nearLower = median - (median - lower) / 4;
  const nearUpper = median + (upper - median) / 4;
  if (reading < nearLower) return `${subject} di bawah median WHO.`;
  if (reading > nearUpper) return `${subject} di atas median WHO.`;
  return `${subject} di sekitar median WHO.`;
}

export function growthTicks(min, max) {
  if (min === max) {
    min = Math.max(0, min - .5);
    max += .5;
  }
  const target = Math.max(.01, (max - min) / 4);
  const magnitude = 10 ** Math.floor(Math.log10(target));
  const step = magnitude * [1, 2, 5, 10].find((factor) => factor >= target / magnitude);
  const first = Math.floor(min / step);
  const last = Math.ceil(max / step);
  return Array.from({ length: last - first + 1 }, (_, index) => (first + index) * step);
}
