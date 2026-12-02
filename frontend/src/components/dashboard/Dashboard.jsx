"use client";

import { useCallback, useEffect, useState } from "react";
import useSession from "../../hooks/useSession";
import { invitationFromHash } from "../../utils/navigation";
import AuthForm from "../auth/AuthForm";
import Brand from "../common/Brand";
import useConfirm from "../common/ConfirmDialog";
import { AppBanner, Toast, useToast } from "../common/Feedback";
import Workspace from "./Workspace";

const invitationKey = "growth-invitation";

export default function Dashboard({ nonce, children }) {
  const [invitation, setInvitation] = useState(null);
  const [notice, setNotice] = useState(null);
  const [loggingOut, setLoggingOut] = useState(false);
  const [confirm, confirmDialog] = useConfirm();
  const { toast, dispatch, notify } = useToast();
  const dismiss = useCallback(() => setNotice(null), []);
  const onError = useCallback((error) => {
    if (error.name !== "AbortError") setNotice(error.message);
  }, []);
  const { signedIn, api, authenticate, authenticateGoogle, changePassword, logout } = useSession(onError);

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

  const signOut = useCallback(async () => {
    if (!await confirm({
      title: "Keluar dari zegrow?",
      message: "Kamu perlu masuk lagi untuk melihat catatan keluarga di perangkat ini.",
      confirmLabel: "Ya, keluar",
    })) return;
    dismiss();
    setLoggingOut(true);
    try {
      await logout();
    } catch (error) {
      onError(error);
    } finally {
      setLoggingOut(false);
    }
  }, [confirm, dismiss, logout, onError]);

  const banner = <AppBanner message={notice} dismiss={dismiss} />;
  const confirmation = <Toast {...{ toast, dispatch }} />;

  if (signedIn) {
    return <>{confirmDialog}<Workspace {...{ api, changePassword, invitation, banner, confirmation, onError, notify, signOut, loggingOut }}
      onInvitationSettled={(keepVisible) => {
        sessionStorage.removeItem(invitationKey);
        if (!keepVisible) setInvitation(null);
      }}>{children}</Workspace></>;
  }

  return (
    <>
      <header className="site-header"><Brand /></header>
      {confirmation}
      <main className="public-main">
        {banner}
        {signedIn === null && <output className="status-text">Memuat zegrow…</output>}
        {signedIn === false && <AuthForm nonce={nonce} google={Boolean(process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID)} authenticate={async (data, signup) => {
          dismiss();
          await authenticate(data, signup);
        }} {...{ authenticateGoogle, onError, notify }} clearNotice={dismiss} />}
      </main>
    </>
  );
}
