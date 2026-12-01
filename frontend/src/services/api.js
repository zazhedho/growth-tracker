export async function request(path, method, data, token) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = "Bearer " + token;
  if (data !== undefined) headers["Content-Type"] = "application/json";
  try {
    const response = await fetch("/api" + path, {
      method, headers, body: data === undefined ? undefined : JSON.stringify(data), cache: "no-store",
    });
    const payload = response.headers.get("Content-Type")?.includes("application/json") && response.status !== 204
      ? await response.json()
      : {};
    return { status: response.status, ok: response.ok, data: payload.data };
  } catch {
    throw new Error("Server belum bisa dihubungi. Coba lagi.");
  }
}

export function messageFor(path, status) {
  if (path === "/family-invitations/accept" && status === 400) {
    return "Undangan sudah dipakai, kedaluwarsa, atau tidak valid.";
  }
  return ({
    400: "Periksa kembali data yang diisi.",
    401: "Email atau kata sandi tidak sesuai.",
    403: "Akun ini tidak memiliki akses.",
    404: "Data tidak ditemukan.",
    409: "Data ini sudah terdaftar.",
    429: "Terlalu banyak percobaan. Tunggu sebentar.",
  })[status] || "Permintaan gagal. Coba lagi.";
}
