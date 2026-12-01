import { useEffect, useState } from "react";
import Brand from "../common/Brand";
import ChildDashboard from "./ChildDashboard";
import FamilySidebar from "./FamilySidebar";

export default function Workspace({ api, invitation, onInvitationAccepted, onError, notify, accountControls, account, status }) {
  const [families, setFamilies] = useState(null);
  const [selectedFamily, setSelectedFamily] = useState("");
  const [timezone, setTimezone] = useState(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    Promise.all([api("/families"), api("/growth/settings", "GET", undefined, false)])
      .then(([entries, settings]) => {
        if (!active) return;
        setTimezone(settings.timezone);
        setFamilies(entries);
        setLoadFailed(false);
      }).catch((error) => {
        if (!active) return;
        setLoadFailed(error.name !== "AbortError");
        onError(error);
      });
    return () => { active = false; };
  }, [api, attempt, onError]);

  const family = families?.find((entry) => entry.id === selectedFamily) || families?.[0];

  if (!families || !timezone) {
    return (
      <section className="workspace" aria-label="Catatan keluarga">
        <aside className="sidebar">
          <Brand />
          <div className="account-links">{accountControls}</div>
        </aside>
        <div className="workspace-content">
          {status}
          {account || (loadFailed
            ? <button type="button" onClick={() => { notify(null); setLoadFailed(false); setAttempt(attempt + 1); }}>Coba lagi</button>
            : <p role="status">Memuat ruang keluarga…</p>)}
        </div>
      </section>
    );
  }

  async function createFamily(data) {
    const created = await api("/families", "POST", data);
    setFamilies((entries) => [...entries, created]);
    setSelectedFamily(created.id);
    notify(null);
  }

  async function acceptInvitation() {
    const joined = await api("/family-invitations/accept", "POST", { token: invitation });
    onInvitationAccepted();
    setFamilies(await api("/families"));
    setSelectedFamily(joined.family_id);
    notify("Berhasil bergabung ke keluarga.");
  }

  return (
    <section id="workspace" className="workspace" aria-label="Catatan keluarga">
      <FamilyWorkspace key={family?.id || ""} {...{
        api, families, family, timezone, invitation, onError, notify, createFamily, acceptInvitation, accountControls, account, status,
      }} onSelectFamily={setSelectedFamily} />
    </section>
  );
}

function FamilyWorkspace({ api, families, family, timezone, invitation, onError, notify,
  createFamily, acceptInvitation, onSelectFamily, accountControls, account, status }) {
  const [children, setChildren] = useState(null);
  const [selectedChild, setSelectedChild] = useState("");
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (!family) return;
    let active = true;
    api("/families/" + family.id + "/children")
      .then((entries) => { if (active) setChildren(entries); })
      .catch((error) => {
        if (!active) return;
        setLoadFailed(error.name !== "AbortError");
        onError(error);
      });
    return () => { active = false; };
  }, [api, family, attempt, onError]);

  const child = children?.find((entry) => entry.id === selectedChild) || children?.[0];

  async function createChild(data) {
    const created = await api("/families/" + family.id + "/children", "POST", data);
    setChildren((entries) => [...(entries || []), created]);
    setSelectedChild(created.id);
    notify(null);
  }

  return (
    <>
      <FamilySidebar {...{
        api, families, family, children, child, timezone, invitation, onError, notify, createFamily,
        acceptInvitation, createChild, onSelectFamily, accountControls,
      }} onSelectChild={setSelectedChild} />
      <div className="workspace-content">
        {status}
        {account}
        <div hidden={Boolean(account)}>
          {child && <ChildDashboard key={child.id} {...{ child, timezone, api, onError, notify }} />}
          {!child && (
            <section className="empty-panel">
              <h1>{family ? "Tambah profil anak" : "Mulai catatan keluarga"}</h1>
              {family && !children && !loadFailed && <p role="status">Memuat profil anak…</p>}
              {loadFailed && <button type="button" onClick={() => {
                notify(null);
                setLoadFailed(false);
                setAttempt(attempt + 1);
              }}>Muat profil anak</button>}
              {family && children?.length === 0 && <p>Tambahkan profil anak untuk mulai mencatat pengukuran dan perkembangannya.</p>}
              {!family && <p>Buat ruang keluarga atau terima undangan untuk mulai mencatat.</p>}
            </section>
          )}
        </div>
      </div>
    </>
  );
}
