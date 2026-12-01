import { useState } from "react";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import AnimalFace from "../common/AnimalFace";
import GoogleSignIn from "./GoogleSignIn";
import { request } from "../../services/api";

export default function AuthForm({ nonce, google, authenticate, authenticateGoogle, onError, clearNotice }) {
  const [mode, setMode] = useState("login");
  const [requested, setRequested] = useState(false);
  const signup = mode === "signup";
  const forgot = mode === "forgot";
  const title = forgot ? "Lupa kata sandi" : signup ? "Buat akun" : "Masuk";

  async function submit(data) {
    clearNotice();
    if (forgot) {
      await request("/user/forgot-password", "POST", data).catch(() => null);
      setRequested(true);
    } else {
      await authenticate(data, signup);
    }
  }

  function switchMode(next) {
    setMode(next);
    setRequested(false);
    clearNotice();
  }

  return (
    <section className="auth-panel" aria-labelledby="auth-title">
      <div className="auth-intro">
        <div className="auth-characters" aria-hidden="true">
          <span className="ribbon-lilac"><AnimalFace animal={0} /></span>
          <span className="ribbon-butter"><AnimalFace animal={2} /></span>
          <span className="ribbon-mint"><AnimalFace animal={4} /></span>
        </div>
        <h1>Tumbuh kembang si kecil</h1>
        <p>Catat pengukuran dan perkembangan anak bersama keluarga.</p>
      </div>
      <div className="auth-form">
        <h2 id="auth-title">{title}</h2>
        {requested ? <p role="status">Jika email terdaftar, tautan untuk mengatur ulang kata sandi akan dikirim.</p> : (
          <ActionForm key={mode} className="auth-fields" action={submit} onError={onError}
            submitLabel={forgot ? "Kirim tautan" : signup ? "Daftar" : "Masuk"}>
            {signup && <Field label="Nama" name="name" autoComplete="name" required minLength={3} maxLength={100} />}
            <Field label="Email" name="email" type="email" autoComplete={forgot ? "email" : "username"} required maxLength={100} />
            {signup && <Field label="Nomor HP" name="phone" type="tel" autoComplete="tel" required minLength={9} maxLength={15} />}
            {!forgot && <Field label="Kata sandi" name="password" type="password" required
              autoComplete={signup ? "new-password" : "current-password"} minLength={signup ? 8 : undefined}
              maxLength={signup ? 64 : 72} />}
          </ActionForm>
        )}
        {mode === "login" && (
          <>
            <button type="button" className="quiet" onClick={() => switchMode("forgot")}>Lupa kata sandi?</button>
            {google ? <GoogleSignIn nonce={nonce} authenticate={authenticateGoogle} onError={onError} clearNotice={clearNotice} />
              : process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID && <a className="text-action" href="/">Masuk dengan Google di beranda</a>}
          </>
        )}
        <button type="button" className="quiet" onClick={() => switchMode(mode === "login" ? "signup" : "login")}>
          {mode === "login" ? "Buat akun baru" : "Kembali ke masuk"}
        </button>
      </div>
    </section>
  );
}
