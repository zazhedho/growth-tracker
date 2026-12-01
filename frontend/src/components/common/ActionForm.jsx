import { useState } from "react";

export default function ActionForm({ action, onError, submitLabel, submitClass, actions, closeDetails, children, ...props }) {
  const [saving, setSaving] = useState(false);

  async function submit(event) {
    event.preventDefault();
    const form = event.currentTarget;
    setSaving(true);
    try {
      await action(Object.fromEntries(new FormData(form)));
      form.reset();
      const details = closeDetails && form.closest("details");
      if (details) details.open = false;
    } catch (error) {
      onError(error);
    } finally {
      setSaving(false);
    }
  }

  const submitButton = <button type="submit" className={submitClass} disabled={saving}>{submitLabel}</button>;
  return (
    <form {...props} onSubmit={submit} aria-busy={saving}>
      {children}
      {actions ? <div className="actions">{submitButton}{actions}</div> : submitButton}
    </form>
  );
}
