"use client";

import { useCallback, useEffect, useState } from "react";
import useSession from "../../hooks/useSession";
import AuthForm from "../auth/AuthForm";
import Workspace from "./Workspace";

const invitationKey = "growth-invitation";

export default function Dashboard() {
  const { signedIn, api, authenticate, logout } = useSession();
  const [invitation, setInvitation] = useState(null);
  const [notice, setNotice] = useState(null);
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
      setLoggingOut(false);
    }
  }

  return (
    <>
      <header className="site-header">
        <a className="brand" href="/">Catatan Tumbuh</a>
        {signedIn && <button type="button" className="quiet" disabled={loggingOut} onClick={signOut}>Keluar</button>}
      </header>
      <main>
        <p className={notice?.error ? "notice error" : "notice"} role="status" aria-live="polite" hidden={!notice}>
          {notice?.text}
        </p>
        {signedIn === null && <p role="status">Memuat Catatan Tumbuh…</p>}
        {signedIn === false && <AuthForm authenticate={async (data, signup) => {
          notify(null);
          await authenticate(data, signup);
        }} onError={onError} />}
        {signedIn && <Workspace api={api} invitation={invitation} onInvitationAccepted={() => {
          sessionStorage.removeItem(invitationKey);
          setInvitation(null);
        }} onError={onError} notify={notify} />}
      </main>
    </>
  );
}
