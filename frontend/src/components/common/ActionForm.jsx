import { createContext, useRef, useState } from "react";
import { fieldMessage, trimmedName } from "../../utils/form-validation";

export const FormErrors = createContext({});
const requiredGroupMessage = "Isi setidaknya satu hasil ukur.";

export default function ActionForm({
  action, submitLabel, submitClass, submitDisabled, actions, requiredGroup, initialErrors, initialFormError,
  auxiliaryError, children, afterActions, ...props
}) {
  const pending = useRef(false);
  const [saving, setSaving] = useState(false);
  const [errors, setErrors] = useState(initialErrors ?? {});
  const [formError, setFormError] = useState(initialFormError);
  const message = auxiliaryError || formError;

  async function submit(event) {
    event.preventDefault();
    if (pending.current || submitDisabled) return;
    setFormError("");
    const form = event.currentTarget;
    const data = Object.fromEntries(new FormData(form));
    const fields = Array.from(form.elements).filter((field) => field.willValidate);
    const messages = {};
    for (const field of fields) {
      let message = fieldMessage(field);
      if (field.dataset?.trim !== undefined) {
        const trimmed = trimmedName(field.value, field.dataset.minLength, field.dataset.maxLength);
        data[field.name] = trimmed.value;
        message = trimmed.message;
      }
      if (message) messages[field.name] = message;
    }
    if (requiredGroup && !requiredGroup.some((name) => data[name])) {
      const name = requiredGroup[0];
      messages[name] ||= requiredGroupMessage;
    }
    setErrors(messages);
    if (Object.keys(messages).length) {
      fields.find((field) => Object.hasOwn(messages, field.name))?.focus();
      return;
    }

    pending.current = true;
    setSaving(true);
    try {
      await action(data);
      form.reset();
    } catch (error) {
      if (error.name !== "AbortError") setFormError(error.message);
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
          {message && <p className="form-error" role="alert">{message}</p>}
          <div className="actions">
            <button type="submit" className={submitClass} disabled={submitDisabled}>
              {saving ? "Sedang diproses…" : submitLabel}
            </button>
            {actions}
          </div>
          {afterActions}
        </fieldset>
      </FormErrors.Provider>
    </form>
  );
}
