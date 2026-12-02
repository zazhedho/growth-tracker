import { useLayoutEffect, useRef } from "react";
import { todayIn } from "../../utils/dates";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";

export default function AddChildDialog({ createChild, timezone, onClose }) {
  const dialog = useRef(null);
  const title = useRef(null);

  useLayoutEffect(() => {
    const modal = dialog.current;
    if (!modal.open) {
      modal.showModal();
      modal.querySelector("input").focus();
    }
  }, []);

  function keepFocus(event) {
    if (event.key !== "Tab") return;
    const controls = event.currentTarget.querySelectorAll("input:enabled, select:enabled, button:enabled");
    const first = controls[0];
    const last = controls[controls.length - 1];
    if (!first || (event.shiftKey && (event.target === first || event.target === title.current)) ||
      (!event.shiftKey && event.target === last)) {
      event.preventDefault();
      (event.shiftKey ? last : first)?.focus();
    }
  }

  return (
    <dialog ref={dialog} className="sheet child-dialog" aria-labelledby="add-child-title" onClose={onClose} onKeyDown={keepFocus}
      onCancel={(event) => {
        if (event.currentTarget.querySelector("form[aria-busy=true]")) event.preventDefault();
      }}>
      <h2 ref={title} id="add-child-title" tabIndex={-1}>Tambah anak</h2>
      <ActionForm action={async (data) => {
        title.current.focus();
        await createChild(data);
        dialog.current?.close();
      }} submitLabel="Simpan profil"
        actions={<button type="button" className="secondary" onClick={() => dialog.current?.close()}>Batal</button>}>
        <Field label="Nama panggilan" name="name" trim maxLength={80} required />
        <Field label="Tanggal lahir" name="birth_date" type="date" max={todayIn(timezone)} required />
        <Field label="Jenis kelamin" name="sex" required defaultValue="">
          <option value="">Pilih</option>
          <option value="F">Perempuan</option>
          <option value="M">Laki-laki</option>
        </Field>
      </ActionForm>
    </dialog>
  );
}
