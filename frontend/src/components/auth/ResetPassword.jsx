"use client";

import { useEffect, useState } from "react";
import { messageFor, request } from "../../services/api";
import { passwordHint, passwordMaxLength, resetToken } from "../../utils/form-validation";
import ActionForm from "../common/ActionForm";
import Brand from "../common/Brand";
import Field from "../common/Field";

export default function ResetPassword() {
  const [token, setToken] = useState(undefined);
  const [notice, setNotice] = useState("");
  const [saved, setSaved] = useState(false);
  useEffect(() => {
    setToken(resetToken(new URLSearchParams(location.search)));
  }, []);

  async function reset(data) {
    setNotice("");
    const path = "/user/reset-password";
    const result = await request(path, "POST", { token, new_password: data.new_password });
    if (!result.ok) throw new Error(messageFor(path, result.status, result.error));
    history.replaceState(null, "", location.pathname);
    setToken(null);
    setSaved(true);
  }

  return (
    <>
      <header className="site-header"><Brand /></header>
      <main className="public-main">
        <section className="sheet reset-panel" aria-labelledby="reset-title">
          <h1 id="reset-title">Atur ulang kata sandi</h1>
          {token === undefined && <output className="status-text">Memuat formulir…</output>}
          {token === null && <output className="status-text">{saved
            ? "Kata sandi berhasil diperbarui. Masuk dengan kata sandi baru."
            : "Tautan tidak valid. Minta tautan baru dari halaman masuk."}</output>}
          {notice && <p className="notice error" role="alert">{notice}</p>}
          {token && <ActionForm action={reset} onError={(error) => setNotice(error.message)} submitLabel="Simpan kata sandi">
            <Field label="Kata sandi baru" name="new_password" type="password" autoComplete="new-password"
              required maxLength={passwordMaxLength} data-password-policy="" hint={passwordHint} />
          </ActionForm>}
          <a className="text-action" href="/">Kembali ke masuk</a>
        </section>
      </main>
    </>
  );
}
