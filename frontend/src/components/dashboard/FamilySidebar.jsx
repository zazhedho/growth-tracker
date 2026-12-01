import { useEffect, useRef, useState } from "react";
import { todayIn } from "../../utils/dates";
import ActionForm from "../common/ActionForm";

export default function FamilySidebar({ api, families, family, children, child, timezone, invitation, onError,
  notify, createFamily, acceptInvitation, createChild, onSelectFamily, onSelectChild }) {
  const [inviteLink, setInviteLink] = useState("");
  const inviteField = useRef(null);

  useEffect(() => {
    if (inviteLink) inviteField.current?.focus();
  }, [inviteLink]);

  async function createInvitation() {
    const invite = await api("/families/" + family.id + "/invitations", "POST");
    setInviteLink(location.origin + "/#undangan=" + encodeURIComponent(invite.token));
    notify(null);
  }

  async function copyInvitation() {
    inviteField.current.select();
    try {
      await navigator.clipboard.writeText(inviteLink);
      notify("Tautan disalin.");
    } catch {
      notify("Salin tautan yang dipilih.");
    }
  }

  return (
    <aside className="sidebar" aria-label="Keluarga dan anak">
      <h2>Keluarga</h2>
      {family && <label>Ruang keluarga
        <select value={family.id} onChange={(event) => onSelectFamily(event.target.value)}>
          {families.map((entry) => <option key={entry.id} value={entry.id}>{entry.name}</option>)}
        </select>
      </label>}
      <details id="new-family">
        <summary>Buat keluarga</summary>
        <ActionForm className="compact" action={createFamily} onError={onError} submitLabel="Buat keluarga" closeDetails>
          <label>Nama keluarga<input name="name" maxLength={80} required /></label>
        </ActionForm>
      </details>
      {family?.role === "owner" && <details id="invite-actions">
        <summary>Undang anggota</summary>
        <ActionForm className="compact" action={createInvitation} onError={onError}
          submitLabel="Buat tautan" submitClass="secondary">
          <p>Tautan berlaku 3 hari dan bisa dipakai sekali.</p>
        </ActionForm>
        {inviteLink && <div className="compact">
          <label>Tautan undangan<input ref={inviteField} readOnly value={inviteLink} /></label>
          <button type="button" className="secondary" onClick={copyInvitation}>Salin tautan</button>
        </div>}
      </details>}
      {invitation && <ActionForm className="compact" action={acceptInvitation} onError={onError} submitLabel="Terima undangan">
        <p>Kamu membuka tautan undangan keluarga.</p>
      </ActionForm>}
      {family && <div className="children-panel">
        {child && <label>Profil anak
          <select value={child.id} onChange={(event) => onSelectChild(event.target.value)}>
            {children.map((entry) => <option key={entry.id} value={entry.id}>{entry.name}</option>)}
          </select>
        </label>}
        {children && <details id="new-child">
          <summary>Tambah anak</summary>
          <ActionForm className="compact" action={createChild} onError={onError} submitLabel="Simpan profil" closeDetails>
            <label>Nama panggilan<input name="name" maxLength={80} required /></label>
            <label>Tanggal lahir<input name="birth_date" type="date" max={todayIn(timezone)} required /></label>
            <label>Jenis kelamin
              <select name="sex" required defaultValue="">
                <option value="">Pilih</option>
                <option value="F">Perempuan</option>
                <option value="M">Laki-laki</option>
              </select>
            </label>
          </ActionForm>
        </details>}
      </div>}
    </aside>
  );
}
