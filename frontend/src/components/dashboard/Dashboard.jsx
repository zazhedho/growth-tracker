"use client";

import { usePathname } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import useSession from "../../hooks/useSession";
import { invitationFromHash } from "../../utils/navigation";
import AuthForm from "../auth/AuthForm";
import Brand from "../common/Brand";
import useConfirm from "../common/ConfirmDialog";
import Workspace from "./Workspace";

const invitationKey = "growth-invitation";

export default function Dashboard({ nonce, children }) {
  const { signedIn, api, authenticate, authenticateGoogle, changePassword, logout } = useSession();
  const pathname = usePathname();
  // Google needs the CSP of the original document, even after client-side navigation.
  const [documentPath] = useState(pathname);
  const [invitation, setInvitation] = useState(null);
  const [notice, setNotice] = useState(null);
  const [loggingOut, setLoggingOut] = useState(false);
  const [confirm, confirmDialog] = useConfirm();

  useEffect(() => {
    function loadInvitation() {
      const linked = invitationFromHash(location.hash);
      if (linked) {
        sessionStorage.setItem(invitationKey, linked);
        history.replaceState(history.state, "", location.pathname + location.search);
      }
      setInvitation(sessionStorage.getItem(invitationKey));
    }
    loadInvitation();
    window.addEventListener("hashchange", loadInvitation);
    return () => window.removeEventListener("hashchange", loadInvitation);
  }, []);

  const onError = useCallback((error) => {
    if (error.name !== "AbortError") setNotice({ text: error.message, error: true });
  }, []);

  const notify = useCallback((text) => setNotice(text ? { text } : null), []);

  async function signOut() {
    if (!await confirm({
      title: "Keluar dari zegrow?",
      message: "Kamu perlu masuk lagi untuk melihat catatan keluarga di perangkat ini.",
      confirmLabel: "Ya, keluar",
    })) return;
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

  const status = (
    <p className={notice?.error ? "notice error" : "notice"} role="status" aria-live="polite" hidden={!notice}>
      {notice?.text}
    </p>
  );

  if (signedIn) {
    return <>{confirmDialog}<Workspace {...{ api, changePassword, invitation, status, onError, notify, signOut, loggingOut }} onInvitationAccepted={() => {
      sessionStorage.removeItem(invitationKey);
      setInvitation(null);
    }}>{children}</Workspace></>;
  }

  return (
    <>
      <header className="site-header"><Brand /></header>
      <main className="public-main">
        {status}
        {signedIn === null && <p role="status">Memuat zegrow…</p>}
        {signedIn === false && <AuthForm nonce={nonce} google={pathname === "/" && documentPath === "/"} authenticate={async (data, signup) => {
          notify(null);
          await authenticate(data, signup);
        }} {...{ authenticateGoogle, onError }} clearNotice={() => notify(null)} />}
      </main>
    </>
  );
}
