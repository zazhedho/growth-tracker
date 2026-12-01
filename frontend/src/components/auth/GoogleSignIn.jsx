import Script from "next/script";
import { useRef, useState } from "react";

const clientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;

export default function GoogleSignIn({ nonce, authenticate, onError, clearNotice }) {
  const container = useRef(null);
  const pending = useRef(false);
  const [loading, setLoading] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  if (!clientId) return null;

  function ready() {
    const identity = window.google.accounts.id;
    identity.initialize({
      client_id: clientId,
      callback: async ({ credential }) => {
        if (!container.current || pending.current || !credential) return;
        pending.current = true;
        setLoading(true);
        clearNotice();
        try {
          await authenticate(credential);
        } catch (error) {
          onError(error);
        } finally {
          pending.current = false;
          setLoading(false);
        }
      },
    });
    identity.renderButton(container.current, { type: "standard", size: "large", shape: "pill", locale: "id", text: "signin_with" });
  }

  return (
    <div className="google-signin" aria-busy={loading}>
      <Script src="https://accounts.google.com/gsi/client" strategy="afterInteractive" nonce={nonce}
        onReady={ready} onError={() => setUnavailable(true)} />
      <div ref={container} hidden={loading || unavailable} />
      {loading && <output className="status-text">Sedang masuk dengan Google…</output>}
      {unavailable && <output className="status-text">Tombol Google belum bisa dimuat. Muat ulang untuk mencoba lagi.</output>}
    </div>
  );
}
