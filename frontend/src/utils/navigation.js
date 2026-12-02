export const navigationItems = [
  { href: "/", label: "Catatan", icon: "records" },
  { href: "/imunisasi", label: "Imunisasi", icon: "immunization" },
  { href: "/keluarga", label: "Keluarga", icon: "family" },
  { href: "/akun", label: "Akun", icon: "account" },
];

export function selectedEntry(entries, id) {
  return entries?.find((entry) => entry.id === id) ?? entries?.[0];
}

export function readPreference(browser, storage, key) {
  try {
    return browser[storage].getItem(key) ?? null;
  } catch {
    return null;
  }
}

export function writePreference(browser, storage, key, value) {
  try {
    browser[storage].setItem(key, value);
  } catch {
    // The current view still works when browser storage is blocked.
  }
}

export function invitationSettled(status) {
  return status === 400 || status === 409;
}

export function invitationFromHash(hash) {
  return new URLSearchParams(hash.slice(1)).get("undangan") || null;
}
