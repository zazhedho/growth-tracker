import assert from "node:assert/strict";
import test from "node:test";
import { messageFor } from "../services/api.js";
import { matchesConfirmation } from "./form-validation.js";
import { selectedEntry } from "./navigation.js";

test("typed confirmation matches the whole name regardless of case or surrounding whitespace", () => {
  assert.equal(matchesConfirmation("  rArA  ", "Rara"), true);
  assert.equal(matchesConfirmation("Ra", "Rara"), false);
  assert.equal(matchesConfirmation("Bu Rara", "Rara"), false);
  assert.equal(matchesConfirmation(" ", "Rara"), false);
});

test("selection keeps a surviving entry or falls back to the first available profile", () => {
  const first = { id: "first" };
  const second = { id: "second" };
  assert.equal(selectedEntry([first, second], second.id), second);
  assert.equal(selectedEntry([first], second.id), first);
  assert.equal(selectedEntry([], first.id), undefined);
  assert.equal(selectedEntry(undefined, first.id), undefined);
});

test("child update displays the birth-date conflict detail", () => {
  const path = "/children/11111111-1111-1111-1111-111111111111";
  const detail = "Tanggal lahir tidak boleh setelah tanggal catatan anak yang paling awal.";
  assert.equal(messageFor(path, 400, detail.toLowerCase().slice(0, -1)), detail);
  assert.equal(messageFor(path, 400, "unrecognized error"), "Periksa kembali data yang diisi.");
});
