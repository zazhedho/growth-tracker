import { useContext, useId, useState } from "react";
import { FormErrors } from "./ActionForm";

export default function Field({ label, labelAction, type, name, children, ...props }) {
  const id = useId();
  const message = useContext(FormErrors)[name];
  const [visible, setVisible] = useState(false);
  const password = type === "password";
  const attributes = { ...props, id, name, "aria-invalid": Boolean(message), "aria-describedby": message ? id + "-error" : undefined };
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
      {message && <p id={id + "-error"} className="field-error" role="alert">{message}</p>}
    </div>
  );
}
