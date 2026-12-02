import { useEffect, useRef, useState } from "react";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";

export default function FamilyPanel({ api, families, family, onSelectFamily, createFamily, onError, notify }) {
  return (
    <article className="child-panel" aria-labelledby="family-title">
      <h1 id="family-title">Keluarga</h1>
      {families.length > 0 && <section className="sheet" aria-labelledby="family-list-title">
        <h2 id="family-list-title">Ruang keluarga</h2>
        <ul className="session-list family-list">
          {families.map(({ id, name, role }) => (
            <li key={id}>
              <div>
                <strong>{name}</strong>
                <p className="muted">{role === "owner" ? "Pemilik" : "Anggota"}</p>
              </div>
              {id === family?.id ? <span className="chip">Terpilih</span>
                : <button className="secondary" type="button"
                  aria-label={"Pilih keluarga " + name} onClick={() => onSelectFamily(id)}>Pilih</button>}
            </li>
          ))}
        </ul>
      </section>}
      <div className="family-actions">
        <section className="sheet family-action" aria-labelledby="create-family-title">
          <h2 id="create-family-title">Buat keluarga</h2>
          <ActionForm action={createFamily} onError={onError} submitLabel="Buat keluarga" submitClass="secondary">
            <Field label="Nama keluarga" name="name" trim maxLength={80} required />
          </ActionForm>
        </section>
        {family?.role === "owner" && <InvitationPanel key={family.id} {...{ api, family, onError, notify }} />}
      </div>
    </article>
  );
}

function InvitationPanel({ api, family, onError, notify }) {
  const [inviteLink, setInviteLink] = useState("");
  const inviteField = useRef(null);

  useEffect(() => {
    if (inviteLink) inviteField.current?.focus();
  }, [inviteLink]);

  async function createInvitation() {
    const invite = await api("/families/" + family.id + "/invitations", { method: "POST" });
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
    <section className="sheet family-action" aria-labelledby="invite-title">
      <h2 id="invite-title">Undang anggota</h2>
      <ActionForm action={createInvitation} onError={onError} submitLabel="Buat tautan">
        <p>Tautan berlaku 3 hari dan bisa dipakai sekali.</p>
      </ActionForm>
      {inviteLink && <div className="invite-link">
        <label>Tautan undangan<input ref={inviteField} readOnly value={inviteLink} /></label>
        <button type="button" className="secondary" onClick={copyInvitation}>Salin tautan</button>
      </div>}
    </section>
  );
}
