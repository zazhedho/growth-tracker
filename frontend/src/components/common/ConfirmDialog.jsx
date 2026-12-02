import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import { matchesConfirmation } from "../../utils/form-validation";
import Field from "./Field";

function ConfirmDialog({ title, message, confirmLabel, requireText, loadMessage, action, danger, onDone }) {
  const dialog = useRef(null);
  const cancel = useRef(null);
  const pending = useRef(false);
  const id = useId();
  const [typed, setTyped] = useState("");
  const [loadedMessage, setLoadedMessage] = useState(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const ready = (!loadMessage || loadedMessage !== null) && (!requireText || matchesConfirmation(typed, requireText));

  useLayoutEffect(() => {
    const modal = dialog.current;
    if (!modal.open) {
      modal.showModal();
      cancel.current.focus();
    }
  }, []);

  useEffect(() => {
    if (!loadMessage) return;
    let active = true;
    loadMessage().then((loaded) => {
      if (active) setLoadedMessage(loaded);
    }).catch((cause) => {
      if (active && cause.name !== "AbortError") setError(cause.message);
    });
    return () => { active = false; };
  }, [loadMessage]);

  async function submit(event) {
    event.preventDefault();
    if (!ready || pending.current) return;
    pending.current = true;
    setSaving(true);
    setError("");
    try {
      await action?.();
      dialog.current?.close("confirm");
    } catch (cause) {
      if (cause.name !== "AbortError") setError(cause.message);
    } finally {
      pending.current = false;
      setSaving(false);
    }
  }

  return (
    <dialog ref={dialog} className="sheet child-dialog confirm-dialog" role="alertdialog"
      aria-labelledby={id + "-title"} aria-describedby={id + "-message"}
      onCancel={(event) => { if (pending.current) event.preventDefault(); }}
      onClose={() => onDone(dialog.current.returnValue === "confirm")}>
      <h2 id={id + "-title"}>{title}</h2>
      <p id={id + "-message"}>{loadedMessage ?? message}</p>
      <form onSubmit={submit} aria-busy={saving}>
        {requireText && <Field name="confirmation"
          label={<>Ketik <strong className="confirm-name">{requireText}</strong> untuk konfirmasi</>}
          hint="Huruf besar dan kecil dianggap sama. Spasi di awal dan akhir diabaikan."
          autoComplete="off" value={typed} disabled={saving} onChange={(event) => setTyped(event.target.value)} />}
        {error && <p className="form-error" role="alert">{error}</p>}
        <div className="actions">
          <button ref={cancel} type="button" className="secondary" disabled={saving}
            onClick={() => dialog.current.close()}>Batal</button>
          <button type="submit" className={danger ? "danger" : undefined} disabled={!ready || saving}>
            {saving ? "Sedang diproses…" : confirmLabel}
          </button>
        </div>
      </form>
    </dialog>
  );
}

export default function useConfirm() {
  const [request, setRequest] = useState(null);
  const confirm = useCallback((options) => new Promise((resolve) => setRequest({ ...options, resolve })), []);
  const dialog = request && <ConfirmDialog {...request} onDone={(confirmed) => {
    request.resolve(confirmed);
    setRequest(null);
  }} />;
  return [confirm, dialog];
}
