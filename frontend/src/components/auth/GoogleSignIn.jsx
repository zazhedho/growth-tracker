import Script from "next/script";
import { useEffect, useRef, useState } from "react";
import { SectionLoadError } from "../common/Feedback";
import { newLoginNonce } from "../../utils/oidc-nonce";

const clientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;

export default function GoogleSignIn({ nonce, authenticate, onError, clearNotice, text }) {
  const wrapper = useRef(null);
  const container = useRef(null);
  const pending = useRef(false);
  const loginNonce = useRef(null);
  if (loginNonce.current === null) loginNonce.current = newLoginNonce();
  const [ready, setReady] = useState(false);
  const [loading, setLoading] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    if (!ready) return;
    const element = wrapper.current;
    const button = container.current;
    const zoom = Number(getComputedStyle(button).zoom);
    let buttonWidth;
    const observer = new ResizeObserver(([entry]) => {
      const width = Math.min(400, Math.floor(entry.contentRect.width / zoom));
      if (!width || width === buttonWidth) return;
      buttonWidth = width;
      button.replaceChildren();
      window.google.accounts.id.renderButton(button, {
        type: "standard", size: "large", shape: "pill", locale: "id", text, width: String(width),
      });
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [ready, text]);

  if (!clientId) return null;

  function initialize() {
    const identity = window.google.accounts.id;
    identity.initialize({
      client_id: clientId,
      nonce: loginNonce.current,
      callback: async ({ credential }) => {
        if (!container.current || pending.current || !credential) return;
        pending.current = true;
        setLoading(true);
        clearNotice();
        try {
          await authenticate(credential, loginNonce.current);
        } catch (error) {
          onError(error);
        } finally {
          pending.current = false;
          setLoading(false);
        }
      },
    });
    setReady(true);
  }

  return (
    <div ref={wrapper} className="google-signin" aria-busy={loading}>
      <Script src="https://accounts.google.com/gsi/client" strategy="afterInteractive" nonce={nonce}
        onReady={initialize} onError={() => setUnavailable(true)} />
      <div ref={container} className="google-signin-button" hidden={loading || unavailable} />
      {loading && <output className="status-text">Sedang masuk dengan Google…</output>}
      {unavailable && <SectionLoadError onRetry={() => location.reload()}>Tombol Google belum bisa dimuat.</SectionLoadError>}
    </div>
  );
}
