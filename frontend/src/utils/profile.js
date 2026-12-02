export function profileUpdate(saved, { name, phone, current_password }) {
  const data = {};
  const nextName = name?.trim();
  const nextPhone = phone?.trim();
  if (nextName && nextName !== saved.name) data.name = nextName;
  if (nextPhone && nextPhone !== saved.phone) {
    data.phone = nextPhone;
    data.current_password = current_password;
  }
  return data;
}
