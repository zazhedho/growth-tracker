import { useId, useLayoutEffect, useRef } from "react";
import { todayIn } from "../../utils/dates";
import ActionForm from "../common/ActionForm";
import useConfirm from "../common/ConfirmDialog";
import Field from "../common/Field";

const deleteLabel = "Hapus profil anak";

export default function AddChildDialog({ saveChild, timezone, onClose, child, deleteChild, onDeleted }) {
  const dialog = useRef(null);
  const title = useRef(null);
  const [confirm, confirmDialog] = useConfirm();
  const titleId = useId();
  const heading = child ? "Ubah data anak" : "Tambah anak";

  async function removeProfile() {
    const removed = await confirm({
      title: `Hapus profil ${child.name}?`,
      message: `Semua pengukuran, milestone, dan catatan imunisasi ${child.name} akan dihapus permanen dan tidak bisa dikembalikan.`,
      confirmLabel: deleteLabel,
      requireText: child.name,
      action: deleteChild,
      danger: true,
    });
    if (removed) onDeleted(child);
  }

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
    <>
      <dialog ref={dialog} className="sheet child-dialog" aria-labelledby={titleId} onClose={onClose} onKeyDown={keepFocus}
        onCancel={(event) => {
          if (event.currentTarget.querySelector("form[aria-busy=true]")) event.preventDefault();
        }}>
        <h2 ref={title} id={titleId} tabIndex={-1}>{heading}</h2>
        <ActionForm action={async (data) => {
          title.current.focus();
          await saveChild(data);
          dialog.current?.close();
        }} submitLabel={child ? "Simpan perubahan" : "Simpan profil"}
          actions={<button type="button" className="secondary" onClick={() => dialog.current?.close()}>Batal</button>}
          afterActions={deleteChild && <div className="danger-zone">
            <h3>Zona berbahaya</h3>
            <button type="button" className="danger-outline" aria-haspopup="dialog" onClick={removeProfile}>{deleteLabel}</button>
          </div>}>
          <Field label="Nama panggilan" name="name" trim maxLength={80} defaultValue={child?.name} required />
          <Field label="Tanggal lahir" name="birth_date" type="date" max={todayIn(timezone)} defaultValue={child?.birth_date.slice(0, 10)} required />
          <Field label="Jenis kelamin" name="sex" required defaultValue={child?.sex ?? ""}>
            <option value="">Pilih</option>
            <option value="F">Perempuan</option>
            <option value="M">Laki-laki</option>
          </Field>
        </ActionForm>
      </dialog>
      {confirmDialog}
    </>
  );
}
