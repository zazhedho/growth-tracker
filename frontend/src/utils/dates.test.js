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
