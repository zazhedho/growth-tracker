import assert from "node:assert/strict";
import test from "node:test";
import { characterFor } from "./characters.js";
import { fieldMessage, resetToken } from "./form-validation.js";

test("assigns stable characters across all six animals and five ribbons", () => {
  const ids = Array.from({ length: 150 }, (_, i) => `97bc3e00-13ad-4afe-99a3-${String(i).padStart(12, "0")}`);
  const characters = ids.map(characterFor);
  assert.deepEqual(characters, ids.map(characterFor));
  assert.equal(new Set(characters.map((entry) => entry.animal)).size, 6);
  assert.equal(new Set(characters.map((entry) => entry.ribbon)).size, 5);
  assert.ok(characters.every((entry) => /^#[a-f0-9]{6}$/i.test(entry.tone)));
});

test("reports localized messages for browser constraints", () => {
  assert.equal(fieldMessage({ validity: { valueMissing: true } }), "Wajib diisi.");
  assert.equal(fieldMessage({ validity: { typeMismatch: true }, type: "email" }), "Masukkan email yang valid.");
  assert.equal(fieldMessage({ validity: { tooShort: true }, minLength: 8 }), "Isi minimal 8 karakter.");
  assert.equal(fieldMessage({ validity: { rangeOverflow: true }, type: "number", max: "60" }), "Nilai maksimal 60.");
  assert.equal(fieldMessage({ validity: { valid: true, valueMissing: true } }), "");
  assert.equal(fieldMessage({ validity: { badInput: true, valueMissing: true }, type: "number" }), "Masukkan angka yang valid.");
  assert.equal(fieldMessage({ validity: { badInput: true }, type: "date" }), "Masukkan tanggal yang valid.");
  assert.equal(fieldMessage({ validity: { tooLong: true }, maxLength: 64 }), "Isi maksimal 64 karakter.");
  assert.equal(fieldMessage({ validity: { rangeUnderflow: true, stepMismatch: true }, type: "number", min: "0.5" }), "Nilai minimal 0.5.");
  assert.equal(fieldMessage({ validity: { rangeUnderflow: true }, type: "date" }), "Tanggal terlalu awal.");
  assert.equal(fieldMessage({ validity: { rangeOverflow: true }, type: "date" }), "Tanggal terlalu akhir.");
  assert.equal(fieldMessage({ validity: { stepMismatch: true } }), "Isi dengan maksimal dua angka desimal.");
  assert.equal(fieldMessage({ validity: { typeMismatch: true }, type: "url" }), "Periksa kembali isian ini.");
});

test("accepts only a single nonempty URL-safe reset token", () => {
  assert.equal(resetToken(new URLSearchParams("token=aB-%5F123")), "aB-_123");
  for (const query of ["", "token=", "token=%20", "token=%2B", "token=one&token=two"]) {
    assert.equal(resetToken(new URLSearchParams(query)), null);
  }
});
