import { useEffect, useRef, useState } from "react";
import { ageInMonths, formatDate, todayIn } from "../../utils/dates";
import { characterFor } from "../../utils/characters";
import ActionForm from "../common/ActionForm";
import AnimalFace from "../common/AnimalFace";
import Brand from "../common/Brand";
import DisclosureSummary from "../common/DisclosureSummary";
import Field from "../common/Field";

export default function FamilySidebar({ api, families, family, children, child, timezone, invitation, onError,
  notify, createFamily, acceptInvitation, createChild, onSelectFamily, onSelectChild, accountControls }) {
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

  const today = todayIn(timezone);
  return (
    <aside className="sidebar" aria-label="Keluarga dan anak">
      <Brand />
      {family && <section className="children-panel" aria-labelledby="children-title">
        <h2 id="children-title">Profil anak</h2>
        {children?.length > 0 && (
          <ul className="character-strip">
            {children.map((entry) => {
              const character = characterFor(entry.id);
              const age = Math.floor(ageInMonths(entry.birth_date, today));
              return (
                <li key={entry.id}>
                  <button className={`character-card ribbon-${character.ribbon}`} type="button"
                    aria-pressed={entry.id === child?.id} onClick={() => onSelectChild(entry.id)}>
                    <span className="character-portrait"><AnimalFace animal={character.animal} /></span>
                    <span className="character-details">
                      <strong className="name-plate">{entry.name}</strong>
                      <span className="chip">{age <= 0 ? "Belum 1 bulan" : `${age} bulan`}</span>
                      <span className="character-birthday">{formatDate.format(new Date(entry.birth_date))}</span>
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
        {children && <details id="new-child">
          <DisclosureSummary>Tambah anak</DisclosureSummary>
          <ActionForm className="compact" action={createChild} onError={onError} submitLabel="Simpan profil" closeDetails>
            <Field label="Nama panggilan" name="name" maxLength={80} required />
            <Field label="Tanggal lahir" name="birth_date" type="date" max={today} required />
            <Field label="Jenis kelamin" name="sex" required defaultValue="">
              <option value="">Pilih</option>
              <option value="F">Perempuan</option>
              <option value="M">Laki-laki</option>
            </Field>
          </ActionForm>
        </details>}
      </section>}
      <div className="sidebar-bottom">
        <details className="family-menu" open={!family || undefined}>
          <DisclosureSummary>Keluarga{family && <span className="family-name">{family.name}</span>}</DisclosureSummary>
          {family && <label className="family-choice">Ruang keluarga
            <select value={family.id} onChange={(event) => onSelectFamily(event.target.value)}>
              {families.map((entry) => <option key={entry.id} value={entry.id}>{entry.name}</option>)}
            </select>
          </label>}
          <details id="new-family">
            <DisclosureSummary>Buat keluarga</DisclosureSummary>
            <ActionForm className="compact" action={createFamily} onError={onError} submitLabel="Buat keluarga" closeDetails>
              <Field label="Nama keluarga" name="name" maxLength={80} required />
            </ActionForm>
          </details>
          {family?.role === "owner" && <details id="invite-actions">
            <DisclosureSummary>Undang anggota</DisclosureSummary>
            <ActionForm className="compact" action={createInvitation} onError={onError}
              submitLabel="Buat tautan" submitClass="secondary">
              <p>Tautan berlaku 3 hari dan bisa dipakai sekali.</p>
            </ActionForm>
            {inviteLink && <div className="compact">
              <label className="family-choice">Tautan undangan<input ref={inviteField} readOnly value={inviteLink} /></label>
              <button type="button" className="secondary" onClick={copyInvitation}>Salin tautan</button>
            </div>}
          </details>}
        </details>
        {invitation && <ActionForm className="compact" action={acceptInvitation} onError={onError} submitLabel="Terima undangan">
          <p>Kamu membuka tautan undangan keluarga.</p>
        </ActionForm>}
        <div className="account-links" aria-label="Akun">{accountControls}</div>
      </div>
    </aside>
  );
}
