import { useCallback, useId, useLayoutEffect, useRef, useState } from "react";

function ConfirmDialog({ title, message, confirmLabel, onDone }) {
  const dialog = useRef(null);
  const cancel = useRef(null);
  const id = useId();

  useLayoutEffect(() => {
    const modal = dialog.current;
    if (!modal.open) {
      modal.showModal();
      // The safe choice takes focus, so Enter never confirms by accident.
      cancel.current.focus();
    }
  }, []);

  return (
    <dialog ref={dialog} className="sheet child-dialog confirm-dialog" role="alertdialog"
      aria-labelledby={id + "-title"} aria-describedby={id + "-message"}
      onClose={() => onDone(dialog.current.returnValue === "confirm")}>
      <h2 id={id + "-title"}>{title}</h2>
      <p id={id + "-message"}>{message}</p>
      <form method="dialog" className="actions">
        <button ref={cancel} type="submit" value="cancel" className="secondary">Batal</button>
        <button type="submit" value="confirm">{confirmLabel}</button>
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
