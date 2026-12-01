import { useState } from "react";
import ActionForm from "../common/ActionForm";

export default function AuthForm({ authenticate, onError }) {
  const [signup, setSignup] = useState(null);
  return (
    <section className="auth-panel" aria-labelledby="auth-title">
      <div className="auth-intro">
        <h1 id="auth-title">Tumbuh kembang si kecil</h1>
        <p>Catat pengukuran dan perkembangan anak di satu ruang bersama keluarga.</p>
      </div>
      <div className="auth-form">
        <ActionForm key={signup ? "signup" : "login"} id={signup ? "signup" : "login"} className="auth-fields"
          action={(data) => authenticate(data, signup)} onError={onError} submitLabel={signup ? "Daftar" : "Masuk"}>
          <h2>{signup ? "Buat akun" : "Masuk"}</h2>
          {signup && <label>Nama<input name="name" autoComplete="name" autoFocus required minLength={3} maxLength={100} /></label>}
          <label>Email<input name="email" type="email" autoComplete="username" autoFocus={signup === false} required maxLength={100} /></label>
          {signup && <label>Nomor HP<input name="phone" type="tel" autoComplete="tel" required minLength={9} maxLength={15} /></label>}
          <label>Kata sandi<input name="password" type="password"
            autoComplete={signup ? "new-password" : "current-password"}
            required minLength={signup ? 8 : undefined} maxLength={signup ? 64 : 72} /></label>
        </ActionForm>
        <button type="button" className="quiet" onClick={() => setSignup(!signup)}>
          {signup ? "Sudah punya akun" : "Buat akun baru"}
        </button>
      </div>
    </section>
  );
}
