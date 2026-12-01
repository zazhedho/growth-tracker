import assert from "node:assert/strict";
import test from "node:test";
import { defaultBand } from "./milestones.js";

const milestones = [0, 3, 6, 9, 12, 18].map((from, i, all) => ({ age_from: from, age_until: all[i + 1] ?? 24 }));

test("opens the milestone band that matches the child's age in months", () => {
  assert.equal(defaultBand(milestones, 10.4), 9);
  assert.equal(defaultBand(milestones, 0), 0);
  assert.equal(defaultBand(milestones, 30), 18);
});
