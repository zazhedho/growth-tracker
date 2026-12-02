import { useCallback, useEffect, useLayoutEffect, useReducer, useRef, useState } from "react";
import { toastReducer } from "../../utils/toast";

function DismissButton({ onClick, onFocus, onBlur }) {
  return (
    <button className="message-dismiss" type="button" aria-label="Tutup pesan" onClick={onClick} onFocus={onFocus} onBlur={onBlur}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none"
        stroke="currentColor" strokeWidth="1.75" strokeLinecap="round">
        <path d="m6 6 12 12M18 6 6 18" />
      </svg>
    </button>
  );
}

export function AppBanner({ message, dismiss }) {
  if (!message) return null;
  return (
    <div className="app-banner">
      <p role="alert">{message}</p>
      <DismissButton onClick={dismiss} />
    </div>
  );
}

export function SectionLoadError({ children, onRetry, retryLabel }) {
  return (
    <div className="section-load-error">
      <p className="field-error" role="alert">{children}</p>
      <button className="secondary" type="button" aria-label={retryLabel} onClick={onRetry}>Coba lagi</button>
    </div>
  );
}

export function useToast() {
  const [toast, dispatch] = useReducer(toastReducer, null);
  const notify = useCallback((text) => dispatch({ type: "show", text, now: Date.now() }), []);
  return { toast, dispatch, notify };
}

export function Toast({ toast, dispatch }) {
  const regionRef = useRef(null);
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const paused = hovered || focused;
  const visible = Boolean(toast);

  useLayoutEffect(() => {
    if (!visible) return;
    const region = regionRef.current;
    const message = region.firstElementChild;
    const header = region.previousElementSibling;
    const tabs = header?.querySelector(".workspace-nav");

    function placeToast() {
      if (getComputedStyle(region).position !== "sticky") return;
      const control = document.activeElement;
      if (!control || region.contains(control)) return;
      const top = region.getBoundingClientRect().top;
      const height = message.offsetHeight;
      const focus = control.getBoundingClientRect();
      const gap = 8;
      const overlaps = control !== document.body && focus.bottom + gap > top && focus.top - gap < top + height;
      const offset = overlaps ? focus.bottom + gap - top : 0;
      const limit = tabs?.getBoundingClientRect().top ?? window.innerHeight;
      region.style.setProperty("--toast-focus-offset", offset + "px");
      if (top + offset + height + gap > limit) region.dataset.cramped = "";
      else delete region.dataset.cramped;
    }

    function clearFocus(event) {
      if (!event.relatedTarget) placeToast();
    }

    placeToast();
    const observer = new ResizeObserver(placeToast);
    observer.observe(message);
    if (header) observer.observe(header);
    window.addEventListener("scroll", placeToast, { passive: true });
    window.addEventListener("resize", placeToast);
    document.addEventListener("focusin", placeToast);
    document.addEventListener("focusout", clearFocus);
    return () => {
      observer.disconnect();
      window.removeEventListener("scroll", placeToast);
      window.removeEventListener("resize", placeToast);
      document.removeEventListener("focusin", placeToast);
      document.removeEventListener("focusout", clearFocus);
      region.style.removeProperty("--toast-focus-offset");
      delete region.dataset.cramped;
    };
  }, [visible]);

  useEffect(() => {
    if (!toast) return;
    if (paused) {
      dispatch({ type: "pause", now: Date.now() });
      return;
    }
    if (toast.deadline === null) {
      dispatch({ type: "resume", now: Date.now() });
      return;
    }
    const timer = setTimeout(() => dispatch({ type: "expire", toast }), Math.max(0, toast.deadline - Date.now()));
    return () => clearTimeout(timer);
  }, [toast, paused, dispatch]);

  function dismiss() {
    setHovered(false);
    setFocused(false);
    dispatch({ type: "dismiss" });
  }

  return (
    <div ref={regionRef} className="toast-region" aria-live="polite" aria-atomic="true"
      onMouseEnter={() => setHovered(true)} onMouseLeave={() => setHovered(false)}>
      {toast && <div className="toast">
        <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true" fill="none"
          stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="9" />
          <path d="m8 12 2.5 2.5L16 9" />
        </svg>
        <p key={toast.id}>{toast.text}</p>
        <DismissButton onClick={dismiss} onFocus={() => setFocused(true)} onBlur={() => setFocused(false)} />
      </div>}
    </div>
  );
}
