import assert from "node:assert/strict";
import test from "node:test";
import * as api from "../services/api.js";

const { messageFor, request } = api;

test("localizes failed password setup link requests", () => {
  const path = "/user/forgot-password";
  assert.equal(messageFor(path, 503), "Tautan kata sandi gagal dikirim. Coba lagi.");
  assert.equal(messageFor(path, 429), "Tunggu sebentar sebelum meminta tautan kata sandi lagi.");
});

test("OTP is opt-in and only a successful status can turn it on", async () => {
  const { registrationOTP } = await import("./registration-otp.js");
  assert.equal(registrationOTP(undefined), null);
  assert.equal(registrationOTP({ ok: false, data: { otp_enabled: true, otp_cooldown: 60 } }), null);
  assert.equal(registrationOTP({ ok: true, data: { enabled: true, otp_enabled: false, otp_cooldown: 60 } }), null);
  assert.equal(registrationOTP({ ok: true, data: { otp_enabled: "true", otp_cooldown: 60 } }), null);
  assert.equal(registrationOTP({ ok: true, data: { enabled: true, otp_enabled: true, otp_cooldown: 60 } }), 60);
  assert.equal(registrationOTP({ ok: true, data: { otp_enabled: true, otp_cooldown: 0 } }), 0);
  assert.equal(registrationOTP({ ok: true, data: { otp_enabled: true, otp_cooldown: -1 } }), 0);
});

test("resend cooldown rounds up and never goes below zero", async () => {
  const { remainingSeconds, cooldownSeconds } = await import("./registration-otp.js");
  assert.equal(remainingSeconds(31000, 1000), 30);
  assert.equal(remainingSeconds(31000, 30999), 1);
  assert.equal(remainingSeconds(31000, 32000), 0);
  assert.equal(cooldownSeconds("45"), 45);
  assert.equal(cooldownSeconds("invalid"), 0);
});

test("localizes OTP API errors while keeping other registration failures generic", () => {
  assert.equal(messageFor("/user/register", 400, "invalid or expired OTP"),
    "Kode verifikasi salah atau kedaluwarsa. Coba lagi atau minta kode baru.");
  assert.equal(messageFor("/user/register", 400, "too many OTP attempts"),
    "Terlalu banyak percobaan kode. Minta kode baru.");
  assert.equal(messageFor("/user/register", 400, "otp_code is required"),
    "Kode verifikasi diperlukan. Muat ulang halaman untuk meminta kode.");
  assert.equal(messageFor("/user/register", 400, "other"), "Periksa kembali data yang diisi.");
  assert.equal(messageFor("/user/register/otp/send", 429),
    "Tunggu sebelum meminta kode verifikasi lagi.");
  assert.equal(messageFor("/user/register/otp/send", 400, "registration OTP is disabled"),
    "Verifikasi email sedang dinonaktifkan. Muat ulang halaman untuk melanjutkan.");
  assert.equal(messageFor("/user/register/otp/send", 400, "other"), "Periksa kembali data yang diisi.");
  assert.equal(messageFor("/user/register", 401, "invalid or expired OTP"), "Email atau kata sandi tidak sesuai.");
});

test("localizes invitation, password, profile, and Google errors for their specific routes and statuses", () => {
  const cases = [
    ["/family-invitations/accept", 400, "Undangan sudah dipakai, kedaluwarsa, atau tidak valid."],
    ["/family-invitations/accept", 409, "Akun ini sudah tergabung dalam keluarga tersebut."],
    ["/user/reset-password", 400, "Tautan tidak valid atau kata sandi belum memenuhi syarat. Periksa kata sandi atau minta tautan baru."],
    ["/user/change/password", 400, "Periksa kata sandi saat ini dan pastikan kata sandi baru memenuhi syarat."],
    ["/user", 400, "Periksa kembali isian profil dan kata sandi saat ini."],
    ["/user", 409, "Nomor telepon sudah terdaftar."],
    ["/user/google/login", 401, "Google tidak dapat memverifikasi akun ini. Coba lagi."],
  ];
  for (const [path, status, expected] of cases) {
    assert.equal(messageFor(path, status, "other"), expected, `${path} ${status}`);
    assert.equal(messageFor(path, 403), "Akun ini tidak memiliki akses.", path);
  }
});

test("localizes authkit password errors only on the three new-password routes", () => {
  const cases = [
    ["password must be at least 8 characters long", "Kata sandi minimal 8 karakter."],
    ["password must contain at least 1 lowercase letter (a-z)", "Kata sandi perlu minimal 1 huruf kecil."],
    ["password must contain at least 1 uppercase letter (A-Z)", "Kata sandi perlu minimal 1 huruf besar."],
    ["password must contain at least 1 number (0-9)", "Kata sandi perlu minimal 1 angka."],
    ["password must contain at least 1 symbol (!@#$%^&*...)", "Kata sandi perlu minimal 1 simbol (misalnya ! @ # $)."],
    ["password must be at most 72 bytes long", "Kata sandi maksimal 72 byte."],
  ];
  for (const [error, expected] of cases) {
    assert.equal(messageFor("/user/register", 400, error), expected);
    assert.equal(messageFor("/user/change/password", 400, error), expected);
    assert.equal(messageFor("/user/reset-password", 400, error), expected);
    assert.equal(messageFor("/user/login", 400, error), "Periksa kembali data yang diisi.");
    assert.equal(messageFor("/user/register", 403, error), "Akun ini tidak memiliki akses.");
  }
});

test("only password or identifier failures from registration return users to their details", () => {
  const { registrationDetailsIssue } = api;
  const path = "/user/register";
  const weak = "password must contain at least 1 lowercase letter (a-z)";
  const duplicate = "email or phone already exists";
  assert.deepEqual(registrationDetailsIssue(path, 400, weak), { password: "Kata sandi perlu minimal 1 huruf kecil." });
  assert.deepEqual(registrationDetailsIssue(path, 409, duplicate), { form: "Email atau nomor HP sudah terdaftar." });
  assert.equal(messageFor(path, 409, duplicate), "Data ini sudah terdaftar.");
  assert.equal(registrationDetailsIssue(path, 400, "invalid or expired OTP"), undefined);
  assert.equal(registrationDetailsIssue(path, 400, "too many OTP attempts"), undefined);
  assert.equal(registrationDetailsIssue("/user/login", 400, weak), undefined);
  assert.equal(registrationDetailsIssue("/user", 409, duplicate), undefined);
});

test("uses generic messages for remaining statuses without exposing server errors", () => {
  const cases = [
    [400, "Periksa kembali data yang diisi."],
    [401, "Email atau kata sandi tidak sesuai."],
    [403, "Akun ini tidak memiliki akses."],
    [404, "Data tidak ditemukan."],
    [409, "Data ini sudah terdaftar."],
    [429, "Terlalu banyak percobaan. Tunggu sebentar."],
    [500, "Permintaan gagal. Coba lagi."],
  ];
  for (const [status, expected] of cases) {
    assert.equal(messageFor("/user/login", status, "invalid or expired OTP"), expected, String(status));
  }
});

test("reads OTP error details and retry timing from the actual API envelope", async (context) => {
  context.mock.method(globalThis, "fetch", async () => Response.json({
    error: [{ code: "BAD_REQUEST", message: "invalid or expired OTP" }],
  }, { status: 400, headers: { "Retry-After": "42" } }));
  const path = "/user/register";
  const result = await request(path, "POST", {});
  assert.equal(result.error, "invalid or expired OTP");
  assert.equal(result.retryAfter, "42");
});
