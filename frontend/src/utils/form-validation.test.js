import assert from "node:assert/strict";
import test from "node:test";
import * as validation from "./form-validation.js";

const lowercaseMessage = "Kata sandi perlu minimal 1 huruf kecil.";

test("new passwords report the first unmet rule in authkit order", () => {
  const { passwordProblem } = validation;
  const cases = [
    ["Ab1!", "Kata sandi minimal 8 karakter."],
    ["Aa1éééé", "Kata sandi minimal 8 karakter."],
    ["12345678", lowercaseMessage],
    ["ABCDEFGH1!", lowercaseMessage],
    ["abcdefgh", "Kata sandi perlu minimal 1 huruf besar."],
    ["Abcdefg!", "Kata sandi perlu minimal 1 angka."],
    ["Abcdefg1", "Kata sandi perlu minimal 1 simbol (misalnya ! @ # $)."],
    ["Abcdefg1!", ""],
    ["Abcdef1é", ""],
    ["Abcdef1é" + "é".repeat(31) + "x", ""],
    ["Abcdef1é" + "é".repeat(32), "Kata sandi maksimal 72 byte."],
    ["é".repeat(37), "Kata sandi maksimal 72 byte."],
    ["Abcdefg1!" + "x".repeat(55), ""],
    ["Abcdefg1!" + "x".repeat(56), "Kata sandi maksimal 64 karakter."],
  ];
  for (const [password, message] of cases) assert.equal(passwordProblem(password), message, password);
});

test("server password-policy errors have Indonesian messages", () => {
  const cases = [
    ["password must not contain personal information", "Kata sandi tidak boleh memuat nama atau email Anda."],
    ["password must not contain sequential characters", "Kata sandi tidak boleh berisi deretan karakter berurutan."],
    ["password contains too many repeated digits", "Kata sandi terlalu banyak angka berulang."],
    ["password has appeared in a data breach", "Kata sandi ini pernah bocor di internet. Pilih yang lain."],
    ["password breach check unavailable", "Pemeriksaan kata sandi belum tersedia. Coba lagi sebentar lagi."],
  ];

  for (const [error, message] of cases) assert.equal(validation.passwordErrorMessage(error), message);
  assert.equal(validation.passwordErrorMessage("unrecognized password error"), undefined);
});

test("field validation applies the password policy only to marked inputs", () => {
  const field = { type: "text", value: "12345678", validity: { valid: true } };
  const dataset = { passwordPolicy: "" };
  assert.equal(validation.fieldMessage(field), "");
  assert.equal(validation.fieldMessage({ ...field, dataset }), lowercaseMessage);
  assert.equal(validation.fieldMessage({ ...field, dataset, value: "", validity: { valueMissing: true } }), "Wajib diisi.");
});

test("phone sanitizing keeps digits and at most one leading plus", () => {
  const { sanitizePhone } = validation;
  assert.equal(sanitizePhone("08ab12-34 56x78"), "0812345678");
  assert.equal(sanitizePhone("0812-3456 7890"), "081234567890");
  assert.equal(sanitizePhone(" +62 (812) +34-5678"), "+62812345678");
  assert.equal(sanitizePhone("++62+812"), "+62812");
  assert.equal(sanitizePhone("0812+1234"), "08121234");
  assert.equal(sanitizePhone("abcd"), "");
});

test("phone length includes the plus and the native pattern rejects out-of-range or malformed values", () => {
  const { sanitizePhone, phonePattern, phoneMaxLength, fieldMessage } = validation;
  const allowed = new RegExp(`^(?:${phonePattern})$`);
  assert.equal(phoneMaxLength, 15);
  assert.equal(sanitizePhone("1234567890123456"), "123456789012345");
  assert.equal(sanitizePhone("+123456789012345"), "+12345678901234");
  for (const value of ["123456789", "123456789012345", "+12345678", "+12345678901234"]) {
    assert.equal(allowed.test(value), true, value);
  }
  for (const value of ["12345678", "+1234567", "+123456789012345", "1234567890123456", "1234+67890", "12345678a"]) {
    assert.equal(allowed.test(value), false, value);
  }
  assert.equal(fieldMessage({ type: "tel", value: "12345678a", validity: { patternMismatch: true } }),
    "Nomor HP hanya boleh berisi angka dan tanda + di awal.");
  assert.equal(fieldMessage({ type: "tel", value: "12345678", validity: { patternMismatch: true } }),
    "Nomor HP harus berisi 9–15 karakter.");
});

test("name validation trims only the edges and measures the trimmed value", () => {
  const { trimmedName } = validation;
  assert.deepEqual(trimmedName(" \tNara  Putri  ", 3, 11), { value: "Nara  Putri", message: "" });
  assert.deepEqual(trimmedName(" \t\u00a0 ", 3, 100), { value: "", message: "Nama tidak boleh kosong." });
  assert.deepEqual(trimmedName("   Al   ", 3, 100), { value: "Al", message: "Isi minimal 3 karakter." });
  assert.deepEqual(trimmedName("  Nara ", 3, 3), { value: "Nara", message: "Isi maksimal 3 karakter." });
});

test("OTP sanitizing preserves leading zeros and accepts exactly six digits", () => {
  const { sanitizeOTP, otpPattern, fieldMessage } = validation;
  const allowed = new RegExp(`^(?:${otpPattern})$`);
  assert.equal(sanitizeOTP("0 12-a34+56"), "012345");
  assert.equal(sanitizeOTP("abc"), "");
  assert.equal(allowed.test("012345"), true);
  for (const value of ["01234", "0123456", "+12345", "0123a5"]) assert.equal(allowed.test(value), false);
  assert.equal(fieldMessage({ name: "otp_code", validity: { patternMismatch: true } }),
    "Masukkan kode verifikasi 6 digit.");
});

test("measurement paste strips exponent and sign characters while preserving decimals", () => {
  assert.equal(validation.sanitizeMeasurement("-1e+2E-3.45"), "123.45");
  assert.equal(validation.sanitizeMeasurement("12,34"), "12,34");
});
