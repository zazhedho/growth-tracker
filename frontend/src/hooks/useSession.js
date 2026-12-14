import { useCallback, useEffect, useRef, useState } from "react";
import { messageFor, registrationDetailsIssue, request } from "../services/api";
import { googleLoginRequest } from "../utils/oidc-nonce";

const storageKey = "growth-session";

export default function useSession(onSessionExpired) {
  const [signedIn, setSignedIn] = useState(null);
  const session = useRef(null);
  const version = useRef(0);
  const refreshing = useRef(null);

  const store = useCallback((value) => {
    session.current = value;
    if (value) sessionStorage.setItem(storageKey, JSON.stringify(value));
    else sessionStorage.removeItem(storageKey);
    setSignedIn(Boolean(value));
  }, []);

  useEffect(() => {
    try {
      const value = JSON.parse(sessionStorage.getItem(storageKey) || "null");
      store(value?.access_token ? value : null);
    } catch {
      store(null);
    }
  }, [store]);

  const clear = useCallback(() => {
    version.current++;
    refreshing.current = null;
    store(null);
  }, [store]);

  const api = useCallback(async (path, { method = "GET", data, authenticated = true } = {}) => {
    const generation = version.current;
    const token = authenticated ? session.current?.access_token : undefined;
    const ensureCurrent = () => {
      if (authenticated && version.current !== generation) {
        throw new DOMException("Sesi telah berubah.", "AbortError");
      }
    };
    let result = await request(path, method, data, token);
    ensureCurrent();
    if (result.status === 401 && token && session.current?.refresh_token) {
      if (session.current.access_token === token) {
        if (!refreshing.current) {
          const attempt = request("/user/refresh-token", "POST", { refresh_token: session.current.refresh_token })
            .then((response) => {
              if (response.ok && version.current === generation && session.current?.access_token === token) {
                store(response.data);
              }
            }).finally(() => {
              if (refreshing.current === attempt) refreshing.current = null;
            });
          refreshing.current = attempt;
        }
        await refreshing.current;
      }
      ensureCurrent();
      if (session.current?.access_token && session.current.access_token !== token) {
        result = await request(path, method, data, session.current.access_token);
      }
    }
    ensureCurrent();
    if (result.ok) return result.data;
    if (result.status === 401 && token) {
      clear();
      onSessionExpired(new Error("Sesi berakhir. Masuk kembali untuk melanjutkan."));
      throw new DOMException("Sesi telah berubah.", "AbortError");
    }
    throw Object.assign(new Error(messageFor(path, result.status, result.error)), {
      status: result.status,
      registrationIssue: registrationDetailsIssue(path, result.status, result.error),
    });
  }, [clear, onSessionExpired, store]);

  async function authenticate(data, signup) {
    if (signup) await api("/user/register", { method: "POST", data, authenticated: false });
    const value = await api("/user/login", {
      method: "POST", data: { email: data.email, password: data.password }, authenticated: false,
    });
    version.current++;
    store(value);
  }

  async function authenticateGoogle(credential, nonce) {
    const value = await api("/user/google/login", {
      method: "POST", data: googleLoginRequest(credential, nonce), authenticated: false,
    });
    version.current++;
    store(value);
  }

  const changePassword = useCallback(async (data) => {
    const value = await api("/user/change/password", { method: "PUT", data });
    version.current++;
    refreshing.current = null;
    store(value);
  }, [api, store]);

  const logout = useCallback(async () => {
    try {
      await api("/user/logout", { method: "POST", data: { refresh_token: session.current?.refresh_token } });
    } finally {
      clear();
    }
  }, [api, clear]);

  return { signedIn, api, authenticate, authenticateGoogle, changePassword, logout };
}
