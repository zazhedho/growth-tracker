import assert from "node:assert/strict";
import test from "node:test";
import { toastReducer } from "./toast.js";

function show(text, now, current = null) {
  return toastReducer(current, { type: "show", text, now });
}

test("only the latest toast remains and stale timers cannot dismiss it", () => {
  const first = show("Profil diperbarui.", 100);
  const latest = show("Profil diperbarui.", 200, first);
  assert.notEqual(first, latest);
  assert.notEqual(first.id, latest.id);
  assert.equal(latest.text, "Profil diperbarui.");
  assert.equal(toastReducer(latest, { type: "expire", toast: first }), latest);
  assert.equal(toastReducer(latest, { type: "dismiss" }), null);
});

test("a new toast lasts five seconds and its timer clears it", () => {
  const toast = show("Tautan disalin.", 100);
  assert.equal(toast.deadline, 5100);
  assert.equal(toastReducer(toast, { type: "expire", toast }), null);
});

test("pausing saves the remaining time and resuming uses that time", () => {
  const toast = show("Tautan disalin.", 100);
  const paused = toastReducer(toast, { type: "pause", now: 2100 });
  assert.equal(paused.deadline, null);
  assert.equal(paused.remaining, 3000);
  assert.equal(toastReducer(paused, { type: "expire", toast }), paused);
  assert.equal(toastReducer(paused, { type: "resume", now: 9000 }).deadline, 12000);
});
