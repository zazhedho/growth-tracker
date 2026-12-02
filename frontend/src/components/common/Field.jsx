import { useContext, useId, useState } from "react";
import { FormErrors } from "./ActionForm";
import { phoneMaxLength, phoneMinLength, phonePattern, sanitizePhone } from "../../utils/form-validation";

function sanitizeSelection(field, sanitize, value, start, end = start) {
  field.value = sanitize(value);
  field.setSelectionRange(sanitize(value.slice(0, start)).length, sanitize(value.slice(0, end)).length);
}

export default function Field({ label, labelAction, type, name, hint, trim, minLength, maxLength, sanitize, children, ...props }) {
  const id = useId();
  const message = useContext(FormErrors)[name];
  const [visible, setVisible] = useState(false);
  const password = type === "password";
  const phone = type === "tel";
  const clean = phone ? sanitizePhone : sanitize;
  const describedBy = [hint && id + "-hint", message && id + "-error"].filter(Boolean).join(" ");
  const attributes = {
    ...props, id, name, "aria-invalid": Boolean(message), "aria-describedby": describedBy || undefined,
    ...(trim ? { "data-trim": "", "data-min-length": minLength, "data-max-length": maxLength } : { minLength, maxLength }),
    ...(phone && { inputMode: "tel", autoComplete: "tel", minLength: phoneMinLength, maxLength: phoneMaxLength, pattern: phonePattern }),
    ...(clean && {
      onInput(event) {
        const field = event.currentTarget;
        if (clean(field.value) !== field.value) {
          sanitizeSelection(field, clean, field.value, field.selectionStart, field.selectionEnd);
        }
        props.onInput?.(event);
      },
      onPaste(event) {
        event.preventDefault();
        const field = event.currentTarget;
        const text = event.clipboardData.getData("text");
        const before = field.value.slice(0, field.selectionStart);
        const after = field.value.slice(field.selectionEnd);
        const edited = clean(before + text).slice(0, field.maxLength - after.length);
        sanitizeSelection(field, clean, edited + after, edited.length);
        field.dispatchEvent(new Event("input", { bubbles: true }));
      },
    }),
  };
  const input = password ? (
    <div className="password-field">
      <input {...attributes} type={visible ? "text" : "password"} />
      <button type="button" className="reveal" aria-pressed={visible}
        aria-label={`${visible ? "Sembunyikan" : "Tampilkan"} ${label.toLowerCase()}`}
        title={visible ? "Sembunyikan" : "Tampilkan"} onClick={() => setVisible(!visible)}>
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" fill="none" stroke="currentColor"
          strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M2.5 12s3.5-6.5 9.5-6.5 9.5 6.5 9.5 6.5-3.5 6.5-9.5 6.5S2.5 12 2.5 12Z" />
          <circle cx="12" cy="12" r="3" />
          {visible && <path d="M4 20 20 4" />}
        </svg>
      </button>
    </div>
  ) : <input {...attributes} type={type} />;

  const fieldLabel = <label htmlFor={id}>{label}</label>;

  return (
    <div className="field">
      {labelAction ? <div className="field-label-row">{fieldLabel}{labelAction}</div> : fieldLabel}
      {children ? <select {...attributes}>{children}</select> : input}
      {hint && <p id={id + "-hint"} className="muted">{hint}</p>}
      {message && <p id={id + "-error"} className="field-error" role="alert">{message}</p>}
    </div>
  );
}
