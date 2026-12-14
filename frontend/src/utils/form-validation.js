export const phoneMinLength = 9;
export const phoneMaxLength = 15;
export const phonePattern = String.raw`(?:[0-9]{${phoneMinLength},${phoneMaxLength}}|\+[0-9]{${phoneMinLength - 1},${phoneMaxLength - 1}})`;
export const otpLength = 6;
export const otpPattern = `[0-9]{${otpLength}}`;
export const passwordMaxLength = 64;
export const passwordHint = "Minimal 8 karakter, berisi huruf besar, huruf kecil, angka, dan simbol.";

const passwordEncoder = new TextEncoder();
const passwordRules = [
  {
    fails: (value) => passwordEncoder.encode(value).length > 72,
    error: "password must be at most 72 bytes long",
    message: "Kata sandi maksimal 72 byte.",
  },
  {
    fails: (value) => [...value].length < 8,
    error: "password must be at least 8 characters long",
    message: "Kata sandi minimal 8 karakter.",
  },
  {
    fails: (value) => [...value].length > passwordMaxLength,
    message: `Kata sandi maksimal ${passwordMaxLength} karakter.`,
  },
  {
    fails: (value) => !/[a-z]/.test(value),
    error: "password must contain at least 1 lowercase letter (a-z)",
    message: "Kata sandi perlu minimal 1 huruf kecil.",
  },
  {
    fails: (value) => !/[A-Z]/.test(value),
    error: "password must contain at least 1 uppercase letter (A-Z)",
    message: "Kata sandi perlu minimal 1 huruf besar.",
  },
  {
    fails: (value) => !/\d/.test(value),
    error: "password must contain at least 1 number (0-9)",
    message: "Kata sandi perlu minimal 1 angka.",
  },
  {
    fails: (value) => !/[^a-zA-Z\d]/.test(value),
    error: "password must contain at least 1 symbol (!@#$%^&*...)",
    message: "Kata sandi perlu minimal 1 simbol (misalnya ! @ # $).",
  },
];
const serverPasswordRules = [
  { error: "password must not contain personal information", message: "Kata sandi tidak boleh memuat nama atau email Anda." },
  { error: "password must not contain sequential characters", message: "Kata sandi tidak boleh berisi deretan karakter berurutan." },
  { error: "password contains too many repeated digits", message: "Kata sandi terlalu banyak angka berulang." },
  { error: "password has appeared in a data breach", message: "Kata sandi ini pernah bocor di internet. Pilih yang lain." },
  { error: "password breach check unavailable", message: "Pemeriksaan kata sandi belum tersedia. Coba lagi sebentar lagi." },
];

export function passwordProblem(password) {
  return passwordRules.find(({ fails }) => fails(password))?.message ?? "";
}

export function passwordErrorMessage(error) {
  if (!error) return undefined;
  return passwordRules.find((rule) => rule.error === error)?.message
    ?? serverPasswordRules.find((rule) => rule.error === error)?.message;
}

export function sanitizePhone(value) {
  const cleaned = value.replace(/[^0-9+]/g, "");
  return cleaned.replace(/(?!^)\+/g, "").slice(0, phoneMaxLength);
}

export function sanitizeOTP(value) {
  return value.replace(/\D/g, "").slice(0, otpLength);
}

export function sanitizeMeasurement(value) {
  return value.replace(/[eE+-]/g, "");
}

export function matchesConfirmation(value, name) {
  return value.trim().toLowerCase() === name.trim().toLowerCase();
}

export function trimmedName(raw, min, max) {
  const value = raw.trim();
  if (!value) return { value, message: "Nama tidak boleh kosong." };
  if (value.length < min) return { value, message: `Isi minimal ${min} karakter.` };
  if (value.length > max) return { value, message: `Isi maksimal ${max} karakter.` };
  return { value, message: "" };
}

export function fieldMessage(field) {
  const state = field.validity;
  if (field.dataset?.passwordPolicy !== undefined && !state.valueMissing) return passwordProblem(field.value);
  if (state.valid) return "";
  const format = formatMessage(field, state);
  if (format) return format;
  if (state.valueMissing) return "Wajib diisi.";
  if (state.typeMismatch && field.type === "email") return "Masukkan email yang valid.";
  if (state.tooShort) return `Isi minimal ${field.minLength} karakter.`;
  if (state.tooLong) return `Isi maksimal ${field.maxLength} karakter.`;
  const range = rangeMessage(field, state);
  if (range) return range;
  if (state.stepMismatch) return "Isi dengan maksimal dua angka desimal.";
  return "Periksa kembali isian ini.";
}

function formatMessage(field, state) {
  if (state.badInput) return field.type === "number" ? "Masukkan angka yang valid." : "Masukkan tanggal yang valid.";
  if (field.name === "otp_code" && (state.valueMissing || state.patternMismatch)) {
    return "Masukkan kode verifikasi 6 digit.";
  }
  if (field.type === "tel" && (state.patternMismatch || state.tooShort || state.tooLong)) {
    return /^\+?\d*$/.test(field.value)
      ? `Nomor HP harus berisi ${phoneMinLength}–${phoneMaxLength} karakter.`
      : "Nomor HP hanya boleh berisi angka dan tanda + di awal.";
  }
  return "";
}

function rangeMessage(field, state) {
  if (state.rangeUnderflow) return field.type === "date" ? "Tanggal terlalu awal." : `Nilai minimal ${field.min}.`;
  if (state.rangeOverflow) return field.type === "date" ? "Tanggal terlalu akhir." : `Nilai maksimal ${field.max}.`;
  return "";
}

export function resetToken(params) {
  const tokens = params.getAll("token");
  return tokens.length === 1 && /^[A-Za-z0-9_-]+$/.test(tokens[0]) ? tokens[0] : null;
}
