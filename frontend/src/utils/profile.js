function phoneKey(value) {
  return value.replace(/[^0-9]/g, "").replace(/^0/, "62");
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
