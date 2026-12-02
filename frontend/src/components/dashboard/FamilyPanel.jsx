import { useEffect, useRef, useState } from "react";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import { familyRoleLabel } from "../../utils/family";

const secondaryButton = { type: "button", className: "secondary" };

export default function FamilyPanel({ api, families, family, onSelectFamily, createFamily, onError, notify, membersVersion }) {
  return (
    <article className="child-panel" aria-labelledby="family-title">
      <h1 id="family-title">Keluarga</h1>
      {families.length > 0 && <FamilyList {...{ api, families, family, onSelectFamily, onError, notify, membersVersion }} />}
      <div className="family-actions">
        <section className="sheet family-action" aria-labelledby="create-family-title">
          <h2 id="create-family-title">Buat keluarga</h2>
          <ActionForm action={createFamily} onError={onError} submitLabel="Buat keluarga" submitClass={secondaryButton.className}>
            <Field label="Nama keluarga" name="name" trim maxLength={80} required />
          </ActionForm>
        </section>
        {family?.role === "owner" && <InvitationPanel key={family.id} {...{ api, family, onError, notify }} />}
      </div>
    </article>
  );
}

function FamilyList({ api, families, family, onSelectFamily, onError, notify, membersVersion }) {
  const [userId, setUserId] = useState(null);

  useEffect(() => {
    let active = true;
    api("/user").then((profile) => {
      if (active) setUserId(profile.id);
    }).catch((error) => {
      if (active) onError(error);
    });
    return () => { active = false; };
  }, [api, onError]);

  return (
    <section className="sheet" aria-labelledby="family-list-title">
      <h2 id="family-list-title">Ruang keluarga</h2>
      <ul className="session-list family-list">
        {families.map(({ id, name, role }) => (
          <li key={id}>
            <div className="family-list-heading">
              <div>
                <strong>{name}</strong>
                <p className="muted">{familyRoleLabel(role)}</p>
              </div>
              {id === family?.id ? <span className="chip">Terpilih</span>
                : <button {...secondaryButton}
                  aria-label={"Pilih keluarga " + name} onClick={() => onSelectFamily(id)}>Pilih</button>}
            </div>
            <FamilyMembers {...{ api, id, name, userId, onError, notify, membersVersion }} />
          </li>
        ))}
      </ul>
    </section>
  );
}

function FamilyMembers({ api, id, name, userId, onError, notify, membersVersion }) {
  const [members, setMembers] = useState(null);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    api("/families/" + id + "/members").then((entries) => {
      if (active) setMembers(entries);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setMembers(false);
      onError(error);
    });
    return () => { active = false; };
  }, [api, id, attempt, onError, membersVersion]);

  function retry() {
    notify(null);
    setMembers(null);
    setAttempt((current) => current + 1);
  }

  return (
    <div className="family-members">
      <h3>Anggota</h3>
      {members === null && <output className="status-text">Memuat anggota…</output>}
      {members === false && <>
        <p>Anggota belum bisa dimuat.</p>
        <button {...secondaryButton} aria-label={"Muat ulang anggota " + name} onClick={retry}>Coba lagi</button>
      </>}
      {members?.length === 0 && <p className="muted">Belum ada anggota aktif.</p>}
      {members?.length > 0 && <ul>
        {members.map((member) => (
          <li key={member.user_id}>
            <div><strong>{member.name}{member.user_id === userId && " (kamu)"}</strong> · {familyRoleLabel(member.role)}</div>
            <p className="muted family-member-email">{member.email}</p>
          </li>
        ))}
      </ul>}
    </div>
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
        <button {...secondaryButton} onClick={copyInvitation}>Salin tautan</button>
      </div>}
    </section>
  );
}
