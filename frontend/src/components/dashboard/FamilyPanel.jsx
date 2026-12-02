import { useEffect, useRef, useState } from "react";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";
import useConfirm from "../common/ConfirmDialog";
import { SectionLoadError } from "../common/Feedback";
import { familyRoleLabel } from "../../utils/family";

const familyPath = "/families/";
const ownerRole = "owner";
const memberRole = "member";
const deleteRequest = { method: "DELETE" };
const secondaryButton = { type: "button", className: "secondary" };

export default function FamilyPanel({ api, families, family, onSelectFamily, createFamily, notify, membersVersion, onFamilyRemoved }) {
  return (
    <article className="child-panel workspace-card-grid" aria-labelledby="family-title">
      <h1 id="family-title">Keluarga</h1>
      {families.length > 0 && <FamilyList {...{ api, families, family, onSelectFamily, membersVersion, onFamilyRemoved, notify }} />}
      <div className="family-actions">
        {family?.role === ownerRole && <InvitationPanel key={family.id} {...{ api, family, notify }} />}
        <section className="sheet family-action" aria-labelledby="create-family-title">
          <h2 id="create-family-title">Buat keluarga</h2>
          <ActionForm action={createFamily} submitLabel="Buat keluarga" submitClass={secondaryButton.className}>
            <Field label="Nama keluarga" name="name" trim maxLength={80} required />
          </ActionForm>
        </section>
      </div>
    </article>
  );
}

function FamilyList({ api, families, family, onSelectFamily, membersVersion, onFamilyRemoved, notify }) {
  const [userId, setUserId] = useState(null);
  const [confirm, confirmDialog] = useConfirm();
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    api("/user").then((profile) => {
      if (active) setUserId(profile.id);
    }).catch((error) => {
      if (active && error.name !== "AbortError") setUserId(false);
    });
    return () => { active = false; };
  }, [api, attempt]);

  return (
    <section className="sheet" aria-labelledby="family-list-title">
      <h2 id="family-list-title">Ruang keluarga</h2>
      {userId === false && <SectionLoadError onRetry={() => {
        setUserId(null);
        setAttempt((current) => current + 1);
      }}>Profil kamu belum bisa dimuat.</SectionLoadError>}
      {confirmDialog}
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
            <FamilyMembers {...{ api, id, name, userId, role, membersVersion, confirm, notify }} />
            <FamilyMembershipActions {...{ api, id, name, role, confirm, notify, onFamilyRemoved }} />
          </li>
        ))}
      </ul>
    </section>
  );
}

function FamilyMembers({ api, id, name, userId, role, membersVersion, confirm, notify }) {
  const path = familyPath + id + "/members";
  const [members, setMembers] = useState(null);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    api(path).then((entries) => {
      if (active) setMembers(entries);
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setMembers(false);
    });
    return () => { active = false; };
  }, [api, path, attempt, membersVersion]);

  async function removeMember(member) {
    const removed = await confirm({
      title: `Keluarkan ${member.name} dari ${name}?`,
      message: `${member.name} tidak bisa lagi melihat dan mencatat data anak di keluarga ini.`,
      confirmLabel: "Keluarkan anggota",
      action: () => api(path + "/" + member.user_id, deleteRequest),
      danger: true,
    });
    if (!removed) return;
    setMembers((entries) => entries.filter((entry) => entry.user_id !== member.user_id));
    notify(`${member.name} dikeluarkan dari ${name}.`);
  }

  function retry() {
    setMembers(null);
    setAttempt((current) => current + 1);
  }

  return (
    <div className="family-members">
      <h3>Anggota</h3>
      {members === null && <output className="status-text">Memuat anggota…</output>}
      {members === false && <SectionLoadError onRetry={retry} retryLabel={"Coba lagi memuat anggota " + name}>
        Anggota belum bisa dimuat.
      </SectionLoadError>}
      {members?.length === 0 && <p className="muted">Belum ada anggota aktif.</p>}
      {members?.length > 0 && <ul>
        {members.map((member) => (
          <li key={member.user_id}>
            <div>
              <strong>{member.name}{member.user_id === userId && " (kamu)"}</strong> · {familyRoleLabel(member.role)}
              <p className="muted family-member-email">{member.email}</p>
            </div>
            {role === ownerRole && member.role === memberRole && <button {...secondaryButton}
              aria-label={`Keluarkan ${member.name}`} aria-haspopup="dialog" onClick={() => removeMember(member)}>Keluarkan</button>}
          </li>
        ))}
      </ul>}
    </div>
  );
}

function FamilyMembershipActions({ api, id, name, role, confirm, notify, onFamilyRemoved }) {
  const path = familyPath + id;
  const deleteLabel = "Hapus keluarga";
  const owner = role === ownerRole;

  async function deleteFamily() {
    const deleted = await confirm({
      title: `Hapus ${name}?`,
      message: "Memuat jumlah profil anak…",
      loadMessage: async () => {
        const children = await api(path + "/children");
        return `Keluarga ini berisi ${children.length} profil anak. Semua profil dan catatan anak akan dihapus permanen dan tidak bisa dikembalikan. Semua anggota akan kehilangan akses ke keluarga ini.`;
      },
      confirmLabel: deleteLabel,
      requireText: name,
      action: () => api(path, deleteRequest),
      danger: true,
    });
    if (!deleted) return;
    onFamilyRemoved(id);
    notify(`${name} dihapus.`);
  }

  async function leaveFamily() {
    const left = await confirm({
      title: `Keluar dari ${name}?`,
      message: "Kamu tidak bisa lagi melihat dan mencatat data anak di keluarga ini.",
      confirmLabel: "Ya, keluar",
      action: () => api(path + "/members/me", deleteRequest),
      danger: true,
    });
    if (!left) return;
    onFamilyRemoved(id);
    notify(`Kamu keluar dari ${name}.`);
  }

  return <div className={owner ? "danger-zone" : "family-leave"}>
    {owner && <h3>Zona berbahaya</h3>}
    <button type={secondaryButton.type} className={owner ? "danger-outline" : secondaryButton.className} aria-haspopup="dialog"
      onClick={owner ? deleteFamily : leaveFamily}>{owner ? deleteLabel : "Keluar dari keluarga"}</button>
  </div>;
}

function InvitationPanel({ api, family, notify }) {
  const [inviteLink, setInviteLink] = useState("");
  const [copyFailed, setCopyFailed] = useState(false);
  const inviteField = useRef(null);

  useEffect(() => {
    if (inviteLink) inviteField.current?.focus();
  }, [inviteLink]);

  async function createInvitation() {
    const invite = await api(familyPath + family.id + "/invitations", { method: "POST" });
    setInviteLink(location.origin + "/#undangan=" + encodeURIComponent(invite.token));
    setCopyFailed(false);
    notify("Tautan undangan dibuat.");
  }

  async function copyInvitation() {
    inviteField.current.select();
    setCopyFailed(false);
    try {
      await navigator.clipboard.writeText(inviteLink);
      notify("Tautan disalin.");
    } catch {
      setCopyFailed(true);
    }
  }

  return (
    <section className="sheet family-action" aria-labelledby="invite-title">
      <h2 id="invite-title">Undang anggota</h2>
      <ActionForm action={createInvitation} submitLabel="Buat tautan">
        <p>Tautan berlaku 3 hari dan bisa dipakai sekali.</p>
      </ActionForm>
      {inviteLink && <div className="invite-link">
        <label>Tautan undangan<input ref={inviteField} readOnly value={inviteLink} /></label>
        <button {...secondaryButton} onClick={copyInvitation}>Salin tautan</button>
      </div>}
      {copyFailed && <p className="field-error" role="alert">Tautan gagal disalin. Kamu bisa menyalin tautan yang dipilih.</p>}
    </section>
  );
}
