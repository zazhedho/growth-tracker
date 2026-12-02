import { passwordErrorMessage } from "../utils/form-validation.js";

const registerPath = "/user/register";
const passwordPaths = new Set([registerPath, "/user/change/password", "/user/reset-password"]);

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
    return {
      status: response.status, ok: response.ok, data: payload.data,
      error: Array.isArray(payload.error) ? payload.error[0]?.message : payload.error,
      retryAfter: response.headers.get("Retry-After"),
    };
  } catch {
    throw new Error("Server belum bisa dihubungi. Coba lagi.");
  }
}

function registrationMessage(path, status, error) {
  if (path === registerPath && status === 400) {
    switch (error) {
      case "invalid or expired OTP":
        return "Kode verifikasi salah atau kedaluwarsa. Coba lagi atau minta kode baru.";
      case "too many OTP attempts":
        return "Terlalu banyak percobaan kode. Minta kode baru.";
      case "otp_code is required":
        return "Kode verifikasi diperlukan. Muat ulang halaman untuk meminta kode.";
    }
  }
  if (path === "/user/register/otp/send") {
    if (status === 429) return "Tunggu sebelum meminta kode verifikasi lagi.";
    if (status === 400 && error === "registration OTP is disabled") {
      return "Verifikasi email sedang dinonaktifkan. Muat ulang halaman untuk melanjutkan.";
    }
  }
  return undefined;
}

export function registrationDetailsIssue(path, status, error) {
  if (path !== registerPath) return undefined;
  if (status === 409) return { form: "Email atau nomor HP sudah terdaftar." };
  const password = passwordMessage(path, status, error);
  return password ? { password } : undefined;
}

function passwordMessage(path, status, error) {
  if (status === 400 && passwordPaths.has(path)) return passwordErrorMessage(error);
  return undefined;
}

export function messageFor(path, status, error) {
  const detail = passwordMessage(path, status, error) ?? registrationMessage(path, status, error);
  if (detail) return detail;
  if (path === "/family-invitations/accept" && status === 400) {
    return "Undangan sudah dipakai, kedaluwarsa, atau tidak valid.";
  }
  if (path === "/family-invitations/accept" && status === 409) {
    return "Akun ini sudah tergabung dalam keluarga tersebut.";
  }
  if (path === "/user/reset-password" && status === 400) {
    return "Tautan tidak valid atau kata sandi belum memenuhi syarat. Periksa kata sandi atau minta tautan baru.";
  }
  if (path === "/user/forgot-password") {
    return status === 429 ? "Tunggu sebentar sebelum meminta tautan kata sandi lagi." : "Tautan kata sandi gagal dikirim. Coba lagi.";
  }
  if (path === "/user/change/password" && status === 400) {
    return "Periksa kata sandi saat ini dan pastikan kata sandi baru memenuhi syarat.";
  }
  if (path === "/user" && status === 400) {
    return "Periksa kembali isian profil dan kata sandi saat ini.";
  }
  if (path === "/user" && status === 409) {
    return "Nomor telepon sudah terdaftar.";
  }
  if (path === "/user/google/login" && status === 401) {
    return "Google tidak dapat memverifikasi akun ini. Coba lagi.";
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
