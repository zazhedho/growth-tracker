import { useEffect, useState } from "react";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import useConfirm from "../common/ConfirmDialog";

const deviceDate = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });

export default function AccountPanel({ api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled }) {
  const [profile, setProfile] = useState(null);
  const [sessions, setSessions] = useState(null);
  const [attempt, setAttempt] = useState(0);
  const [failed, setFailed] = useState(false);
  const [revoking, setRevoking] = useState(false);
  const [confirm, confirmDialog] = useConfirm();

  useEffect(() => {
    let active = true;
    api("/user").then((data) => {
      if (active) setProfile(data);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setProfile(false);
      onError(error);
    });
    return () => { active = false; };
  }, [api, onError]);

  useEffect(() => {
    // Without Redis the backend has no session routes, so never call them.
    if (!sessionsEnabled) return undefined;
    let active = true;
    api("/user/sessions").then((data) => {
      if (active) setSessions(data.sessions || []);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setFailed(true);
      onError(error);
    });
    return () => { active = false; };
  }, [api, attempt, onError, sessionsEnabled]);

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
    notify(null);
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
    <article className="child-panel" aria-labelledby="account-title">
      {confirmDialog}
      <div className="account-heading section-header">
        <h1 id="account-title">Akun</h1>
        <button className="secondary account-logout" type="button" disabled={loggingOut} onClick={signOut}>
          {loggingOut ? "Sedang keluar…" : "Keluar"}
        </button>
      </div>
      <section className="sheet" aria-labelledby="profile-title">
        <h2 id="profile-title">Profil</h2>
        {profile === null && <output className="status-text">Memuat profil…</output>}
        {profile === false && <p>Profil belum bisa dimuat.</p>}
        {profile && <dl className="account-profile">
          <div><dt>Nama</dt><dd>{profile.name || "Belum diisi"}</dd></div>
          <div><dt>Email</dt><dd>{profile.email || "Belum diisi"}</dd></div>
          <div><dt>Nomor telepon</dt><dd>{profile.phone || "Belum diisi"}</dd></div>
        </dl>}
      </section>
      <section className="sheet account-sheet" aria-labelledby="password-title">
        <h2 id="password-title">Ubah kata sandi</h2>
        <ActionForm action={async (data) => {
          notify(null);
          await changePassword(data);
          setSessions(null);
          setFailed(false);
          setAttempt((value) => value + 1);
          notify("Kata sandi diperbarui.");
        }} onError={onError} submitLabel="Simpan kata sandi">
          <Field label="Kata sandi saat ini" name="current_password" type="password" required
            autoComplete="current-password" minLength={8} maxLength={64} />
          <Field label="Kata sandi baru" name="new_password" type="password" required
            autoComplete="new-password" minLength={8} maxLength={64} />
        </ActionForm>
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
        {!sessions && (failed ? <button type="button" onClick={() => {
          notify(null);
          setFailed(false);
          setAttempt((value) => value + 1);
        }}>Muat ulang perangkat</button> : <output className="status-text">Memuat perangkat…</output>)}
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
    </article>
  );
}
