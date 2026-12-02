export const phoneMinLength = 9;
export const phoneMaxLength = 15;
export const phonePattern = String.raw`(?:[0-9]{${phoneMinLength},${phoneMaxLength}}|\+[0-9]{${phoneMinLength - 1},${phoneMaxLength - 1}})`;
export const otpLength = 6;
export const otpPattern = `[0-9]{${otpLength}}`;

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

export function trimmedName(raw, min, max) {
  const value = raw.trim();
  if (!value) return { value, message: "Nama tidak boleh kosong." };
  if (value.length < min) return { value, message: `Isi minimal ${min} karakter.` };
  if (value.length > max) return { value, message: `Isi maksimal ${max} karakter.` };
  return { value, message: "" };
}

export function fieldMessage(field) {
  const state = field.validity;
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
