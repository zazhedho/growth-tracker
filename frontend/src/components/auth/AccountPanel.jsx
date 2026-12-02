import { useEffect, useRef, useState } from "react";
import { messageFor, request } from "../../services/api";
import { passwordHint, passwordMaxLength } from "../../utils/form-validation";
import { needsFirstPassword, profileUpdate } from "../../utils/profile";
import { remainingSeconds } from "../../utils/registration-otp";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import { SectionLoadError } from "../common/Feedback";
import useConfirm from "../common/ConfirmDialog";

const deviceDate = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });

function usePasswordSetup(email, notify, onError) {
  const pending = useRef(false);
  const [sending, setSending] = useState(false);
  const [deadline, setDeadline] = useState(0);
  const [now, setNow] = useState(0);
  const seconds = remainingSeconds(deadline, now);

  useEffect(() => {
    if (!seconds) return;
    const timer = setTimeout(() => setNow(Date.now()), 1000);
    return () => clearTimeout(timer);
  }, [seconds, now]);

  async function send() {
    if (pending.current || remainingSeconds(deadline, Date.now())) return;
    pending.current = true;
    setSending(true);
    try {
      const path = "/user/forgot-password";
      const result = await request(path, "POST", { email });
      if (!result.ok) throw new Error(messageFor(path, result.status, result.error));
      const sentAt = Date.now();
      setNow(sentAt);
      setDeadline(sentAt + 60_000);
      notify(`Tautan sudah dikirim ke ${email}. Buka email tersebut untuk membuat kata sandi, dan cek juga folder spam.`);
    } catch (error) {
      onError(error);
    } finally {
      pending.current = false;
      setSending(false);
    }
  }

  return { send, sending, seconds };
}

function PasswordSetupButton({ setup, className = "secondary" }) {
  const { send, sending, seconds } = setup;
  const label = seconds > 0 ? `Kirim ulang dalam ${seconds} dtk` : "Kirim tautan ke email";
  return (
    <button className={className} type="button" disabled={sending || seconds > 0} onClick={send}>
      {sending ? "Sedang mengirim…" : label}
    </button>
  );
}

function PasswordSection({ needsPassword, email, setup, onChange }) {
  return (
    <section className="sheet account-sheet" aria-labelledby="password-title">
      <h2 id="password-title">{needsPassword ? "Buat kata sandi" : "Ubah kata sandi"}</h2>
      {needsPassword ? <div className="account-password-help">
        <p className="muted">
          Akun ini masuk menggunakan Google. Kami akan mengirim tautan ke <strong>{email}</strong> untuk membuat kata sandi pertama kamu.
        </p>
        <PasswordSetupButton setup={setup} />
      </div> : <ActionForm action={onChange} submitLabel="Simpan kata sandi">
        <Field label="Kata sandi saat ini" name="current_password" type="password" required
          autoComplete="current-password" minLength={8} maxLength={64} />
        <Field label="Kata sandi baru" name="new_password" type="password" required
          autoComplete="new-password" maxLength={passwordMaxLength} data-password-policy="" hint={passwordHint} />
      </ActionForm>}
    </section>
  );
}

export default function AccountPanel({ api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled }) {
  const [profile, setProfile] = useState(null);
  const [profileAttempt, setProfileAttempt] = useState(0);
  const [phone, setPhone] = useState(null);
  const restoreProfileFocus = useRef(false);
  const [sessions, setSessions] = useState(null);
  const [attempt, setAttempt] = useState(0);
  const [failed, setFailed] = useState(false);
  const [revoking, setRevoking] = useState(false);
  const [confirm, confirmDialog] = useConfirm();
  const editingProfile = phone !== null;
  const phoneChanged = editingProfile && Boolean(profileUpdate(profile, { phone }).phone);
  const needsPassword = needsFirstPassword(profile);
  const phoneChangeBlocked = phoneChanged && needsPassword;
  const passwordSetup = usePasswordSetup(profile?.email, notify, onError);

  useEffect(() => {
    let active = true;
    api("/user").then((data) => {
      if (active) setProfile(data);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setProfile(false);
    });
    return () => { active = false; };
  }, [api, profileAttempt]);

  useEffect(() => {
    // Without Redis the backend has no session routes, so never call them.
    if (!sessionsEnabled) return undefined;
    let active = true;
    api("/user/sessions").then((data) => {
      if (active) setSessions(data.sessions || []);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setFailed(true);
    });
    return () => { active = false; };
  }, [api, attempt, sessionsEnabled]);

  function retryProfile() {
    setProfile(null);
    setProfileAttempt((current) => current + 1);
  }

  function retrySessions() {
    setFailed(false);
    setSessions(null);
    setAttempt((current) => current + 1);
  }

  function closeProfile() {
    restoreProfileFocus.current = true;
    setPhone(null);
  }

  async function saveProfile(values) {
    const data = profileUpdate(profile, values);
    if (needsPassword && data.phone) return;
    if (Object.keys(data).length) {
      setProfile({ login_provider: profile.login_provider, ...await api("/user", { method: "PUT", data }) });
      notify("Profil diperbarui.");
    }
    closeProfile();
  }

  async function savePassword(data) {
    await changePassword(data);
    setSessions(null);
    setFailed(false);
    setAttempt((value) => value + 1);
    notify("Kata sandi diperbarui.");
  }

  async function removeSessions(id) {
    if (!await confirm(id ? {
      title: "Akhiri sesi perangkat ini?",
      message: "Perangkat tersebut akan keluar dan perlu masuk lagi.",
      confirmLabel: "Ya, akhiri sesi",
    } : {
      title: "Keluar dari perangkat lain?",
      message: "Semua perangkat lain akan keluar. Perangkat yang sedang kamu pakai tetap masuk.",
      confirmLabel: "Ya, keluarkan",
    })) return;
    setRevoking(true);
    try {
      if (id) await api("/user/session/" + encodeURIComponent(id), { method: "DELETE" });
      else await api("/user/sessions/revoke-others", { method: "POST" });
      setSessions((current) => current.filter((session) => id ? session.session_id !== id : session.is_current_session));
      notify(id ? "Sesi perangkat diakhiri." : "Sesi di perangkat lain diakhiri.");
    } catch (error) {
      onError(error);
    } finally {
      setRevoking(false);
    }
  }

  return (
    <article className="child-panel workspace-card-grid" aria-labelledby="account-title">
      {confirmDialog}
      <div className="account-heading section-header">
        <h1 id="account-title">Akun</h1>
        <button className="secondary account-logout" type="button" disabled={loggingOut} onClick={signOut}>
          {loggingOut ? "Sedang keluar…" : "Keluar"}
        </button>
      </div>
      <div className="account-card-stack">
        <section className="sheet account-sheet" aria-labelledby="profile-title">
          <div className="section-header">
            <h2 id="profile-title">Profil</h2>
            {profile && !editingProfile && <button className="secondary" type="button"
              ref={(button) => {
                if (button && restoreProfileFocus.current) {
                  restoreProfileFocus.current = false;
                  button.focus();
                }
              }}
              onClick={() => setPhone(profile.phone || "")}>
              Ubah profil
            </button>}
          </div>
          {profile === null && <output className="status-text">Memuat profil…</output>}
          {profile === false && <SectionLoadError onRetry={retryProfile}>Profil belum bisa dimuat.</SectionLoadError>}
          {profile && !editingProfile && <dl className="account-profile">
            <div><dt>Nama</dt><dd>{profile.name || "Belum diisi"}</dd></div>
            <div><dt>Email</dt><dd>{profile.email || "Belum diisi"}</dd></div>
            <div><dt>Nomor telepon</dt><dd>{profile.phone || "Belum diisi"}</dd></div>
          </dl>}
          {editingProfile && <ActionForm action={saveProfile} submitLabel="Simpan profil"
            submitDisabled={phoneChangeBlocked}
            actions={<button className="secondary" type="button" onClick={closeProfile}>Batal</button>}>
            <Field label="Nama" name="name" defaultValue={profile.name || ""} autoComplete="name"
              trim required minLength={3} maxLength={100} autoFocus />
            <div className="field account-email">
              <strong>Email</strong>
              <p>{profile.email || "Belum diisi"}</p>
              <p className="muted">Email digunakan untuk masuk dan tidak dapat diubah di sini.</p>
            </div>
            <Field label="Nomor telepon" name="phone" type="tel"
              value={phone} onInput={(event) => setPhone(event.target.value)} />
            {phoneChangeBlocked && <div className="actions">
              <p className="muted">Untuk mengganti nomor telepon, buat kata sandi terlebih dahulu.</p>
              <PasswordSetupButton setup={passwordSetup} className="quiet" />
            </div>}
            {phoneChanged && !needsPassword &&
              <Field label="Kata sandi saat ini" name="current_password" type="password"
                autoComplete="current-password" required maxLength={72} />}
          </ActionForm>}
        </section>
        {sessionsEnabled === false && <section className="sheet" aria-labelledby="sessions-title">
          <h2 id="sessions-title">Perangkat aktif</h2>
          <p className="muted">Daftar perangkat belum tersedia di server ini.</p>
        </section>}
        {sessionsEnabled && <section className="sheet" aria-labelledby="sessions-title" aria-busy={revoking}>
          <div className="section-header">
            <h2 id="sessions-title">Perangkat aktif</h2>
            {sessions?.some((session) => !session.is_current_session) &&
              <button type="button" className="secondary" disabled={revoking} onClick={() => removeSessions()}>
                Keluar dari perangkat lain
              </button>}
          </div>
          {revoking && <output className="status-text">Sedang mengakhiri sesi…</output>}
          {failed && <SectionLoadError onRetry={retrySessions}>Daftar perangkat belum bisa dimuat.</SectionLoadError>}
          {!sessions && !failed && <output className="status-text">Memuat perangkat…</output>}
          {sessions?.length === 0 && <p>Belum ada sesi perangkat.</p>}
          {sessions?.length > 0 && <ul className="session-list">
            {sessions.map((session) => (
              <li key={session.session_id}>
                <div>
                  <strong>{session.device_info || "Perangkat"}</strong>
                  <p className="muted">Aktif {deviceDate.format(new Date(session.last_activity))}</p>
                </div>
                {session.is_current_session ? <span className="chip">Perangkat ini</span>
                  : <button type="button" className="quiet" disabled={revoking} onClick={() => removeSessions(session.session_id)}>
                    Akhiri sesi
                  </button>}
              </li>
            ))}
          </ul>}
        </section>}
      </div>
      <PasswordSection needsPassword={needsPassword} email={profile?.email} setup={passwordSetup}
        onChange={savePassword} />
    </article>
  );
}
