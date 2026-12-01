import { createContext, useRef, useState } from "react";
import { fieldMessage } from "../../utils/form-validation";

export const FormErrors = createContext({});
const requiredGroupMessage = "Isi setidaknya satu hasil ukur.";

export default function ActionForm({
  action, onError, submitLabel, submitClass, actions, closeDetails, requiredGroup, children, ...props
}) {
  const pending = useRef(false);
  const [saving, setSaving] = useState(false);
  const [errors, setErrors] = useState({});

  async function submit(event) {
    event.preventDefault();
    if (pending.current) return;
    const form = event.currentTarget;
    const data = Object.fromEntries(new FormData(form));
    const invalid = Array.from(form.elements).filter((field) => field.willValidate && !field.validity.valid);
    const messages = Object.fromEntries(invalid.map((field) => [field.name, fieldMessage(field)]));
    if (requiredGroup && !requiredGroup.some((name) => data[name])) {
      const name = requiredGroup[0];
      messages[name] ||= requiredGroupMessage;
    }
    setErrors(messages);
    if (Object.keys(messages).length) {
      (invalid[0] || form.elements.namedItem(requiredGroup[0]))?.focus();
      return;
    }

    pending.current = true;
    setSaving(true);
    try {
      await action(data);
      form.reset();
      const details = closeDetails && form.closest("details");
      if (details) details.open = false;
    } catch (error) {
      onError(error);
    } finally {
      pending.current = false;
      setSaving(false);
    }
  }

  return (
    <form {...props} noValidate onSubmit={submit} aria-busy={saving}
      onInput={(event) => {
        const { name, value, validity } = event.target;
        if (!name) return;
        setErrors((current) => {
          const next = { ...current, [name]: undefined };
          if (requiredGroup?.includes(name) && value && validity.valid &&
            current[requiredGroup[0]] === requiredGroupMessage) {
            delete next[requiredGroup[0]];
          }
          return next;
        });
      }}>
      <FormErrors.Provider value={errors}>
        <fieldset className="form-fields" disabled={saving}>
          {children}
          <div className="actions">
            <button type="submit" className={submitClass}>
              {saving ? "Sedang diproses…" : submitLabel}
            </button>
            {actions}
          </div>
        </fieldset>
      </FormErrors.Provider>
    </form>
  );
}
