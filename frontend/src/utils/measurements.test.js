import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { growthNote, growthTicks, visibleMeasurementHistory } from "./measurements.js";

const curves = JSON.parse(readFileSync(new URL("../../public/who-curves.json", import.meta.url)));
const child = { name: "Nara", sex: "F", birth_date: "2026-01-01" };
const record = { measured_on: "2026-01-16" };

test("shows the five newest measurements first and expands to the full history", () => {
  const dates = ["01-02", "05-08", "01-16", "06-02", "02-04", "05-08", "05-03"];
  const records = dates.map((date, index) => ({ id: String(index), measured_on: `2026-${date}` }));
  const ids = (rows) => rows.map(({ id }) => id);
  assert.deepEqual(ids(visibleMeasurementHistory(records, false)), ["3", "5", "1", "6", "4"]);
  assert.deepEqual(ids(visibleMeasurementHistory(records, true)), ["3", "5", "1", "6", "4", "2", "0"]);
  assert.deepEqual(ids(records), ["0", "1", "2", "3", "4", "5", "6"]);
});

test("handles empty and short measurement histories", () => {
  assert.deepEqual(visibleMeasurementHistory([], false), []);
  assert.deepEqual(visibleMeasurementHistory([record], false), [record]);
});

test("compares the latest reading to the WHO curves at its fractional age", () => {
  for (const [weight_kg, note] of [
    [3.7, "di sekitar median WHO."],
    [3.3, "di bawah median WHO."],
    [4.8, "di atas median WHO."],
    [2.7, "di bawah garis −2 SD WHO. Bisa dibahas dengan tenaga kesehatan."],
    [4.9, "di atas garis +2 SD WHO. Bisa dibahas dengan tenaga kesehatan."],
  ]) {
    assert.equal(growthNote(child, { ...record, weight_kg, length_cm: 75 }, curves), `Berat Nara ${note}`);
  }
  assert.equal(growthNote(child, { measured_on: "2026-02-01", weight_kg: 5.5 }, curves), "Berat Nara di atas median WHO.");
  assert.equal(growthNote(child, { ...record, length_cm: 52 }, curves), "Panjang badan Nara di sekitar median WHO.");
});

test("uses the child's sex and compares only ages covered by the bundled curves", () => {
  assert.equal(growthNote({ ...child, sex: "M" }, { ...record, weight_kg: 3.6 }, curves), "Berat Nara di bawah median WHO.");
  assert.ok(growthNote(child, { measured_on: "2028-01-01", weight_kg: 10 }, curves));
  assert.equal(growthNote(child, { measured_on: "2028-01-02", weight_kg: 10 }, curves), null);
  assert.equal(growthNote(child, { measured_on: "2025-12-31", weight_kg: 3 }, curves), null);
  assert.equal(growthNote(child, record, curves), null);
  assert.equal(growthNote(child, { ...record, weight_kg: 3.7 }, null), null);
});

test("rounds chart ticks outward to evenly spaced 1, 2, or 5 steps", () => {
  assert.deepEqual(growthTicks(2.4, 12.3), [0, 5, 10, 15]);
  assert.deepEqual(growthTicks(43, 93), [40, 60, 80, 100]);
  assert.deepEqual(growthTicks(43.2, 43.2), [42.5, 43, 43.5, 44]);
});
