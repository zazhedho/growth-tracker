import { useEffect, useRef, useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import AnimalFace from "../common/AnimalFace";
import { SectionLoadError } from "../common/Feedback";
import GoogleSignIn from "./GoogleSignIn";
import { messageFor, request } from "../../services/api";
import { authModeHref, parseAuthMode } from "../../utils/auth-mode";
import { otpLength, otpPattern, passwordHint, passwordMaxLength, sanitizeOTP } from "../../utils/form-validation";
import { cooldownSeconds, registrationOTP, remainingSeconds } from "../../utils/registration-otp";

const modeCopy = {
  login: { title: "Masuk", submitLabel: "Masuk" },
  daftar: { title: "Buat akun", submitLabel: "Daftar" },
  lupa: { title: "Lupa kata sandi", submitLabel: "Kirim tautan" },
};

function AuthFields({ mode, authenticate, clearNotice, onForgot, notify }) {
  const [requested, setRequested] = useState(false);
  const [cooldown, setCooldown] = useState(undefined);
  const [draft, setDraft] = useState(null);
  const [passwordError, setPasswordError] = useState(undefined);
  const [detailsError, setDetailsError] = useState("");
  const [resendError, setResendError] = useState("");
  const [statusFailed, setStatusFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [verifying, setVerifying] = useState(false);
  const [resending, setResending] = useState(false);
  const [deadlines, setDeadlines] = useState({});
  const [now, setNow] = useState(0);
  const signup = mode === "daftar";
  const forgot = mode === "lupa";
  const checkingStatus = signup && cooldown === undefined;
  const needsOTP = signup && cooldown != null;
  const seconds = verifying ? remainingSeconds(deadlines[draft.email.toLowerCase()] ?? 0, now) : 0;

  useEffect(() => {
    if (!signup) return;
    let active = true;
    request("/user/register/status", "GET").then((result) => {
      if (result.status >= 500) throw new Error("Pendaftaran belum bisa dimuat.");
      if (active) setCooldown(registrationOTP(result));
    }).catch(() => {
      if (active) setStatusFailed(true);
    });
    return () => { active = false; };
  }, [signup, attempt]);

  useEffect(() => {
    if (!seconds) return;
    const timer = setTimeout(() => setNow(Date.now()), 1000);
    return () => clearTimeout(timer);
  }, [seconds, now]);

  async function sendCode({ email, phone }) {
    const key = email.toLowerCase();
    const path = "/user/register/otp/send";
    if (remainingSeconds(deadlines[key] ?? 0, Date.now())) throw new Error(messageFor(path, 429));
    const result = await request(path, "POST", { email, phone });
    if (result.ok || result.status === 429) {
      const delay = Math.max(cooldown, cooldownSeconds(result.retryAfter));
      const sentAt = Date.now();
      setNow(sentAt);
      setDeadlines((current) => ({ ...current, [key]: sentAt + delay * 1000 }));
    }
    if (!result.ok) throw new Error(messageFor(path, result.status, result.error));
  }

  async function submit(data) {
    clearNotice();
    if (forgot) {
      await request("/user/forgot-password", "POST", data).catch(() => null);
      setRequested(true);
    } else if (needsOTP) {
      await sendCode(data);
      setDraft(data);
      setPasswordError(undefined);
      setDetailsError("");
      setResendError("");
      setVerifying(true);
    } else {
      await authenticate(data, signup);
    }
  }

  async function resend() {
    setResendError("");
    setResending(true);
    try {
      await sendCode(draft);
      notify("Kode verifikasi dikirim ulang.");
    } catch (error) {
      setResendError(error.message);
    } finally {
      setResending(false);
    }
  }

  async function verify({ otp_code }) {
    setResendError("");
    try {
      await authenticate({ ...draft, otp_code }, true);
    } catch (error) {
      const issue = error.registrationIssue;
      if (!issue) throw error;
      setPasswordError(issue.password);
      setDetailsError(issue.form);
      setVerifying(false);
    }
  }

  if (statusFailed) {
    return <SectionLoadError onRetry={() => {
      setStatusFailed(false);
      setAttempt((current) => current + 1);
    }}>Pendaftaran belum bisa dimuat.</SectionLoadError>;
  }
  if (verifying) {
    return (
      <OTPVerification {...{ draft, verify, seconds, resending, resend, resendError }} onChangeEmail={() => setVerifying(false)} />
    );
  }

  if (requested) {
    return <output className="status-text">Jika email terdaftar, tautan untuk mengatur ulang kata sandi akan dikirim.</output>;
  }

  return <AuthDetails {...{ mode, signup, forgot, draft, passwordError, detailsError, submit, onForgot, checkingStatus, needsOTP }} />;
}

function OTPVerification({ draft, verify, seconds, resending, resend, resendError, onChangeEmail }) {
  const resendLabel = seconds ? `Kirim ulang kode (${seconds} detik)` : "Kirim ulang kode";

  return (
    <ActionForm className="auth-fields" action={verify} submitLabel="Daftar" submitDisabled={resending} auxiliaryError={resendError}
      actions={<>
        <button type="button" className="secondary" disabled={seconds > 0 || resending} onClick={resend}>
          {resending ? "Sedang mengirim…" : resendLabel}
        </button>
        <button type="button" className="quiet" disabled={resending} onClick={onChangeEmail}>Ubah email</button>
      </>}>
      <p className="status-text">Kode dikirim ke {draft.email}</p>
      <Field label="Kode verifikasi" name="otp_code" inputMode="numeric" autoComplete="one-time-code"
        pattern={otpPattern} maxLength={otpLength} sanitize={sanitizeOTP} required autoFocus />
    </ActionForm>
  );
}

function AuthDetails({ mode, signup, forgot, draft, passwordError, detailsError, submit, onForgot, checkingStatus, needsOTP }) {
  const submitLabel = needsOTP ? "Kirim kode verifikasi" : modeCopy[mode].submitLabel;

  return (
    <ActionForm className="auth-fields" action={submit} submitDisabled={checkingStatus}
      initialErrors={{ password: passwordError }} initialFormError={detailsError}
      submitLabel={checkingStatus ? "Memuat pendaftaran…" : submitLabel}>
      {signup && <Field label="Nama" name="name" autoComplete="name" defaultValue={draft?.name}
        trim required minLength={3} maxLength={100} />}
      <Field label="Email" name="email" type="email" autoComplete={forgot ? "email" : "username"}
        defaultValue={draft?.email} autoFocus={Boolean(draft) && !passwordError} required maxLength={100} />
      {signup && <Field label="Nomor HP" name="phone" type="tel" defaultValue={draft?.phone} required />}
      {!forgot && <Field label="Kata sandi" name="password" type="password" required
        labelAction={mode === "login" && (
          <button type="button" className="quiet" onClick={onForgot}>Lupa kata sandi?</button>
        )}
        autoComplete={signup ? "new-password" : "current-password"} maxLength={signup ? passwordMaxLength : 72}
        data-password-policy={signup ? "" : undefined} hint={signup ? passwordHint : undefined}
        defaultValue={draft?.password} autoFocus={Boolean(passwordError)} />}
    </ActionForm>
  );
}

export default function AuthForm({ nonce, google, authenticate, authenticateGoogle, onError, clearNotice, notify }) {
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
        <AuthFields key={mode} {...{ mode, authenticate, clearNotice, notify }} onForgot={() => switchMode("lupa")} />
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
