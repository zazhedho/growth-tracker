"use client";

import { useCallback, useEffect, useState } from "react";
import useSession from "../../hooks/useSession";
import AccountPanel from "../auth/AccountPanel";
import AuthForm from "../auth/AuthForm";
import Brand from "../common/Brand";
import Workspace from "./Workspace";

const invitationKey = "growth-invitation";

export default function Dashboard({ nonce }) {
  const { signedIn, api, authenticate, authenticateGoogle, changePassword, logout } = useSession();
  const [invitation, setInvitation] = useState(null);
  const [notice, setNotice] = useState(null);
  const [accountOpen, setAccountOpen] = useState(false);
  const [loggingOut, setLoggingOut] = useState(false);

  useEffect(() => {
    const linked = new URLSearchParams(location.hash.slice(1)).get("undangan");
    if (linked) {
      sessionStorage.setItem(invitationKey, linked);
      history.replaceState(null, "", location.pathname + location.search);
    }
    setInvitation(sessionStorage.getItem(invitationKey));
  }, []);

  const onError = useCallback((error) => {
    if (error.name !== "AbortError") setNotice({ text: error.message, error: true });
  }, []);

  const notify = useCallback((text) => setNotice(text ? { text } : null), []);

  async function signOut() {
    notify(null);
    setLoggingOut(true);
    try {
      await logout();
    } catch (error) {
      onError(error);
    } finally {
      setAccountOpen(false);
      setLoggingOut(false);
    }
  }

  const status = (
    <p className={notice?.error ? "notice error" : "notice"} role="status" aria-live="polite" hidden={!notice}>
      {notice?.text}
    </p>
  );

  return (
    <>
      {!signedIn && <header className="site-header">
        <Brand />
      </header>}
      <main className={signedIn ? "signed-main" : "public-main"}>
        {!signedIn && status}
        {signedIn === null && <p role="status">Memuat Catatan Tumbuh…</p>}
        {signedIn === false && <AuthForm nonce={nonce} authenticate={async (data, signup) => {
          notify(null);
          await authenticate(data, signup);
        }} {...{ authenticateGoogle, onError }} clearNotice={() => notify(null)} />}
        {signedIn && <Workspace {...{ api, invitation, status }} accountControls={
          <>
            <button type="button" className="quiet" aria-pressed={accountOpen} onClick={() => {
              notify(null);
              setAccountOpen(!accountOpen);
            }}>{accountOpen ? "Kembali ke catatan" : "Profil & keamanan"}</button>
            <button type="button" className="quiet" disabled={loggingOut} onClick={signOut}>
              {loggingOut ? "Sedang keluar…" : "Keluar"}
            </button>
          </>
        } account={accountOpen && <AccountPanel {...{ api, changePassword, onError, notify }} />} onInvitationAccepted={() => {
          sessionStorage.removeItem(invitationKey);
          setInvitation(null);
        }} onError={onError} notify={notify} />}
      </main>
    </>
  );
}
