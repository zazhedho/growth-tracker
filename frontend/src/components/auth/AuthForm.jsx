import { useEffect, useRef, useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import AnimalFace from "../common/AnimalFace";
import GoogleSignIn from "./GoogleSignIn";
import { request } from "../../services/api";
import { authModeHref, parseAuthMode } from "../../utils/auth-mode";

const modeCopy = {
  login: { title: "Masuk", submitLabel: "Masuk" },
  daftar: { title: "Buat akun", submitLabel: "Daftar" },
  lupa: { title: "Lupa kata sandi", submitLabel: "Kirim tautan" },
};

function AuthFields({ mode, authenticate, onError, clearNotice, onForgot }) {
  const [requested, setRequested] = useState(false);
  const signup = mode === "daftar";
  const forgot = mode === "lupa";

  async function submit(data) {
    clearNotice();
    if (forgot) {
      await request("/user/forgot-password", "POST", data).catch(() => null);
      setRequested(true);
    } else {
      await authenticate(data, signup);
    }
  }

  if (requested) {
    return <output className="status-text">Jika email terdaftar, tautan untuk mengatur ulang kata sandi akan dikirim.</output>;
  }

  return (
    <ActionForm className="auth-fields" action={submit} onError={onError} submitLabel={modeCopy[mode].submitLabel}>
      {signup && <Field label="Nama" name="name" autoComplete="name" required minLength={3} maxLength={100} />}
      <Field label="Email" name="email" type="email" autoComplete={forgot ? "email" : "username"} required maxLength={100} />
      {signup && <Field label="Nomor HP" name="phone" type="tel" autoComplete="tel" required minLength={9} maxLength={15} />}
      {!forgot && <Field label="Kata sandi" name="password" type="password" required
        labelAction={mode === "login" && (
          <button type="button" className="quiet" onClick={onForgot}>Lupa kata sandi?</button>
        )}
        autoComplete={signup ? "new-password" : "current-password"} minLength={signup ? 8 : undefined}
        maxLength={signup ? 64 : 72} />}
    </ActionForm>
  );
}

export default function AuthForm({ nonce, google, authenticate, authenticateGoogle, onError, clearNotice }) {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const router = useRouter();
  const mode = parseAuthMode(searchParams);
  const login = mode === "login";
  const forgot = mode === "lupa";
  const heading = useRef(null);
  const previousMode = useRef(mode);

  useEffect(() => {
    if (previousMode.current === mode) return;
    previousMode.current = mode;
    clearNotice();
    heading.current.focus();
  }, [mode, clearNotice]);

  function switchMode(next) {
    router.push(authModeHref(pathname, searchParams, next), { scroll: false });
  }

  const divider = google && <div className="auth-divider">atau</div>;
  const googleButton = google && !forgot && (
    <GoogleSignIn key={mode} {...{ nonce, onError, clearNotice }}
      authenticate={authenticateGoogle} text={login ? "signin_with" : "signup_with"} />
  );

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
        {forgot && (
          <button type="button" className="quiet auth-back" onClick={() => switchMode("login")}>
            <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" stroke="currentColor"
              strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
              <path d="M19 12H5m6-6-6 6 6 6" />
            </svg>
            Kembali ke masuk
          </button>
        )}
        <h2 id="auth-title" ref={heading} tabIndex={-1}>{modeCopy[mode].title}</h2>
        {mode === "daftar" && <>{googleButton}{divider}</>}
        <AuthFields key={mode} {...{ mode, authenticate, onError, clearNotice }} onForgot={() => switchMode("lupa")} />
        {login && <>{divider}{googleButton}</>}
        {!forgot && (
          <p className="auth-footer">
            {login ? "Belum punya akun?" : "Sudah punya akun?"}{" "}
            <button type="button" className="quiet" onClick={() => switchMode(login ? "daftar" : "login")}>
              {login ? "Daftar" : "Masuk"}
            </button>
          </p>
        )}
      </div>
    </section>
  );
}
