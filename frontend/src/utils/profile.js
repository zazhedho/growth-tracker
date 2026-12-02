function phoneKey(value) {
  return value.replace(/\D/g, "").replace(/^0/, "62");
}

export function needsFirstPassword(profile) {
  if (profile?.login_provider !== "google") return false;
  if (!profile.password_changed_at) return true;
  return Math.abs(Date.parse(profile.password_changed_at) - Date.parse(profile.created_at)) <= 3_000;
}

export function profileUpdate(saved, { name, phone, current_password }) {
  const data = {};
  const nextName = name?.trim();
  const nextPhone = phone?.trim();
  if (nextName && nextName !== saved.name) data.name = nextName;
  if (nextPhone && phoneKey(nextPhone) !== phoneKey(saved.phone ?? "")) {
    data.phone = nextPhone;
    data.current_password = current_password;
  }
  return data;
}
