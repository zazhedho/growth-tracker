import assert from "node:assert/strict";
import test from "node:test";
import { ageInMonths, todayIn } from "./dates.js";

test("uses the application's calendar date near midnight", () => {
  const now = new Date("2026-11-30T17:10:00Z");
  assert.equal(todayIn("Asia/Jakarta", now), "2026-12-01");
  assert.equal(todayIn("Pacific/Honolulu", now), "2026-11-30");
});

test("clamps monthly anniversaries to the end of short months", () => {
  assert.equal(ageInMonths("2024-01-31", "2024-02-29"), 1);
  assert.equal(ageInMonths("2024-02-29", "2026-02-28"), 24);
  assert.equal(ageInMonths("2024-01-31", "2024-03-15"), 1 + 15 / 31);
});

test("spells an age in years, months, weeks and days", async () => {
  const { formatAge: spell } = await import("./dates.js");
  const formatAge = (...args) => spell(...args).replaceAll("\u00a0", " ");
  assert.equal(formatAge("2025-09-24", "2026-12-01"), "1 tahun 2 bulan 1 minggu");
  assert.equal(formatAge("2025-09-21", "2026-12-01"), "1 tahun 2 bulan 1 minggu 3 hari");
  assert.equal(formatAge("2026-11-01", "2026-12-01"), "1 bulan");
  assert.equal(formatAge("2026-11-14", "2026-12-01"), "2 minggu 3 hari");
  assert.equal(formatAge("2026-11-30", "2026-12-01"), "1 hari");
  assert.equal(formatAge("2026-12-01", "2026-12-01"), "Baru lahir");
  assert.equal(formatAge("2024-01-31", "2024-02-29"), "1 bulan");
  assert.equal(formatAge("2024-02-29", "2026-02-28"), "2 tahun");
});

test("puts the weekday before a birth date", async () => {
  const { formatBirthDate } = await import("./dates.js");
  assert.equal(formatBirthDate("2026-01-20"), "Selasa, 20 Jan 2026");
});

test("keeps each number with its unit and shortens ages for cards", async () => {
  const { formatAge } = await import("./dates.js");
  assert.equal(formatAge("2025-09-21", "2026-12-01"), "1\u00a0tahun 2\u00a0bulan 1\u00a0minggu 3\u00a0hari");
  assert.equal(formatAge("2025-09-21", "2026-12-01", { short: true }), "1\u00a0thn 2\u00a0bln");
  assert.equal(formatAge("2026-11-14", "2026-12-01", { short: true }), "2\u00a0mgg 3\u00a0hr");
  assert.equal(formatAge("2026-12-01", "2026-12-01", { short: true }), "Baru lahir");
});
