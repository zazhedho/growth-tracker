export function fieldMessage(field) {
  const state = field.validity;
  if (state.valid) return "";
  if (state.badInput) return field.type === "number" ? "Masukkan angka yang valid." : "Masukkan tanggal yang valid.";
  if (state.valueMissing) return "Wajib diisi.";
  if (state.typeMismatch && field.type === "email") return "Masukkan email yang valid.";
  if (state.tooShort) return `Isi minimal ${field.minLength} karakter.`;
  if (state.tooLong) return `Isi maksimal ${field.maxLength} karakter.`;
  const range = rangeMessage(field, state);
  if (range) return range;
  if (state.stepMismatch) return "Isi dengan maksimal dua angka desimal.";
  return "Periksa kembali isian ini.";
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
