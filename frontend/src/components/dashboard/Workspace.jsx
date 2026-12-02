"use client";

import Link from "next/link";
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { invitationSettled, readPreference, selectedEntry, writePreference } from "../../utils/navigation";
import AccountPanel from "../auth/AccountPanel";
import ActionForm from "../common/ActionForm";
import { SectionLoadError } from "../common/Feedback";
import AddChildDialog from "./AddChildDialog";
import ChildDashboard from "./ChildDashboard";
import FamilyPanel from "./FamilyPanel";
import FamilySidebar from "./FamilySidebar";
import Immunization from "./Immunization";

const WorkspaceContext = createContext(null);
const sidebarKey = "growth-sidebar";
const familyKey = "growth-family";
const workspaceStorage = "sessionStorage";
const familiesPath = "/families";
const buttonType = "button";

export default function Workspace({ api, changePassword, invitation, onInvitationSettled, onError, notify, banner, confirmation,
  signOut, loggingOut, children: page }) {
  const [collapsed, setCollapsed] = useState(() => readPreference(window, "localStorage", sidebarKey) === "collapsed");
  const [families, setFamilies] = useState(null);
  const [selectedFamily, setSelectedFamily] = useState(() => readPreference(window, workspaceStorage, familyKey));
  const [timezone, setTimezone] = useState(null);
  const [sessionsEnabled, setSessionsEnabled] = useState(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [childLoad, setChildLoad] = useState(null);
  const [childAttempt, setChildAttempt] = useState(0);
  const [membersVersion, setMembersVersion] = useState(0);
  const [selectedChildren, setSelectedChildren] = useState({});
  const [dialogTrigger, setDialogTrigger] = useState(null);
  const addChildButton = useRef(null);

  useEffect(() => {
    let active = true;
    Promise.all([api(familiesPath), api("/growth/settings", { authenticated: false })])
      .then(([entries, settings]) => {
        if (!active) return;
        setTimezone(settings.timezone);
        setSessionsEnabled(Boolean(settings.sessions));
        setFamilies(entries);
        setLoadFailed(false);
      }).catch((error) => {
        if (!active) return;
        setLoadFailed(error.name !== "AbortError");
      });
    return () => { active = false; };
  }, [api, attempt]);

  const family = selectedEntry(families, selectedFamily);
  const familyId = family?.id;
  const childKey = "growth-child-" + familyId;
  const childLoadForFamily = childLoad?.familyId === familyId ? childLoad : null;
  const children = childLoadForFamily?.entries;
  const selectedChild = selectedChildren[familyId] ?? (familyId && readPreference(window, workspaceStorage, childKey));
  const child = selectedEntry(children, selectedChild);

  useEffect(() => {
    if (!familyId) return;
    let active = true;
    api(familiesPath + "/" + familyId + "/children")
      .then((entries) => { if (active) setChildLoad({ familyId, entries }); })
      .catch((error) => {
        if (!active || error.name === "AbortError") return;
        setChildLoad({ familyId, failed: true });
      });
    return () => { active = false; };
  }, [api, familyId, childAttempt]);

  function toggleSidebar() {
    const next = !collapsed;
    setCollapsed(next);
    writePreference(window, "localStorage", sidebarKey, next ? "collapsed" : "expanded");
  }

  const onSelectFamily = useCallback((id) => {
    if (id !== familyId) {
      setChildLoad(null);
      setSelectedFamily(id);
    }
    writePreference(window, workspaceStorage, familyKey, id);
  }, [familyId]);

  function onSelectChild(id) {
    setSelectedChildren((current) => ({ ...current, [familyId]: id }));
    writePreference(window, workspaceStorage, childKey, id);
  }

  const retryFamilies = useCallback(() => {
    setLoadFailed(false);
    setAttempt((current) => current + 1);
  }, []);

  const retryChildren = useCallback(() => {
    setChildLoad(null);
    setChildAttempt((current) => current + 1);
  }, []);

  const createFamily = useCallback(async (data) => {
    const created = await api(familiesPath, { method: "POST", data });
    setFamilies((entries) => [...entries, created]);
    onSelectFamily(created.id);
    notify("Keluarga dibuat.");
  }, [api, notify, onSelectFamily]);

  async function acceptInvitation() {
    let joined;
    try {
      joined = await api("/family-invitations/accept", { method: "POST", data: { token: invitation } });
    } catch (error) {
      if (invitationSettled(error.status)) onInvitationSettled(true);
      throw error;
    }
    onInvitationSettled();
    setMembersVersion((current) => current + 1);
    onSelectFamily(joined.family_id);
    retryFamilies();
    notify("Berhasil bergabung ke keluarga.");
  }

  async function createChild(data) {
    const created = await api(familiesPath + "/" + familyId + "/children", { method: "POST", data });
    setChildLoad((current) => current?.familyId === familyId && current.entries
      ? { familyId, entries: [...current.entries.filter((entry) => entry.id !== created.id), created] }
      : current);
    onSelectChild(created.id);
    notify("Profil anak ditambahkan.");
  }

  const onChildUpdated = useCallback((saved) => {
    setChildLoad((current) => current?.familyId === saved.family_id && current.entries
      ? { ...current, entries: current.entries.map((entry) => entry.id === saved.id ? saved : entry) }
      : current);
    notify("Data anak diperbarui.");
  }, [notify]);

  const onChildDeleted = useCallback((deleted) => {
    setChildLoad((current) => current?.familyId === deleted.family_id && current.entries
      ? { ...current, entries: current.entries.filter((entry) => entry.id !== deleted.id) }
      : current);
    notify(`Profil ${deleted.name} dihapus.`);
  }, [notify]);

  const onFamilyRemoved = useCallback((id) => {
    const remaining = families.filter((entry) => entry.id !== id);
    setFamilies((entries) => entries.filter((entry) => entry.id !== id));
    if (familyId === id) onSelectFamily(selectedEntry(remaining)?.id ?? "");
    retryFamilies();
  }, [families, familyId, onSelectFamily, retryFamilies]);

  const openAddChild = useCallback((event) => {
    setDialogTrigger(event.currentTarget);
  }, []);

  function closeAddChild() {
    const focusTarget = dialogTrigger?.isConnected ? dialogTrigger : addChildButton.current;
    focusTarget?.focus();
    setDialogTrigger(null);
  }

  const childLoadFailed = childLoadForFamily?.failed;
  const workspace = useMemo(() => ({
    api, changePassword, onError, notify, signOut, loggingOut, families, family, timezone, sessionsEnabled, children, child, loadFailed,
    childLoadFailed, retryFamilies, retryChildren, createFamily, onSelectFamily, openAddChild, membersVersion,
    onChildUpdated, onChildDeleted, onFamilyRemoved,
  }), [api, changePassword, onError, notify, signOut, loggingOut, families, family, timezone, sessionsEnabled, children, child, loadFailed,
    childLoadFailed, retryFamilies, retryChildren, createFamily, onSelectFamily, openAddChild, membersVersion,
    onChildUpdated, onChildDeleted, onFamilyRemoved]);

  return (
    <div id="workspace" className="workspace" data-collapsed={collapsed}>
      <FamilySidebar {...{
        families, family, children, child, timezone, onSelectFamily, onSelectChild, collapsed, toggleSidebar,
        openAddChild, signOut, loggingOut, addChildButton,
      }} />
      {confirmation}
      <main className="workspace-content">
        {banner}
        {families && invitation && <ActionForm className="invitation-banner" action={acceptInvitation}
          submitLabel="Terima undangan" actions={
            <button type="button" className="quiet" onClick={() => onInvitationSettled()}>Abaikan</button>
          }>
          <p>Kamu membuka tautan undangan keluarga.</p>
        </ActionForm>}
        <WorkspaceContext.Provider value={workspace}>{page}</WorkspaceContext.Provider>
        {dialogTrigger && family && <AddChildDialog {...{ timezone }} saveChild={createChild} onClose={closeAddChild} />}
      </main>
    </div>
  );
}

function FamilyLoading({ loadFailed, retryFamilies }) {
  return loadFailed ? <SectionLoadError onRetry={retryFamilies}>Ruang keluarga belum bisa dimuat.</SectionLoadError>
    : <output className="status-text">Memuat ruang keluarga…</output>;
}

export function RecordsPage() {
  return <ChildPage Panel={ChildDashboard} description="Tambahkan profil anak untuk mulai mencatat pengukuran dan perkembangannya." />;
}

export function ImmunizationPage() {
  return <ChildPage Panel={Immunization} description="Tambahkan profil anak untuk mulai mencatat imunisasinya." />;
}

function ChildPage({ Panel, description }) {
  const workspace = useContext(WorkspaceContext);
  const { api, onError, notify, families, family, timezone, children, child, childLoadFailed, retryChildren, openAddChild } = workspace;
  if (!families || !timezone || workspace.loadFailed) return <FamilyLoading {...workspace} />;
  if (child) return <Panel key={child.id} {...{ child, timezone, api, onError, notify }}
    canDeleteChild={family.role === "owner"} onChildUpdated={workspace.onChildUpdated} onChildDeleted={workspace.onChildDeleted} />;
  return (
    <section className="empty-panel">
      <h1>{family ? "Profil anak" : "Mulai catatan keluarga"}</h1>
      {family && !children && !childLoadFailed && <output className="status-text">Memuat profil anak…</output>}
      {childLoadFailed && <SectionLoadError onRetry={retryChildren}>Profil anak belum bisa dimuat.</SectionLoadError>}
      {family && children?.length === 0 && <>
        <p>{description}</p>
        <button type={buttonType} aria-haspopup="dialog" onClick={openAddChild}>Tambah anak</button>
      </>}
      {!family && <>
        <p>Buat ruang keluarga atau terima undangan untuk mulai mencatat.</p>
        <Link className="text-action" href="/keluarga">Buat keluarga</Link>
      </>}
    </section>
  );
}

export function FamilyPage() {
  const workspace = useContext(WorkspaceContext);
  return workspace.families && !workspace.loadFailed ? <FamilyPanel {...workspace} /> : <FamilyLoading {...workspace} />;
}

export function AccountPage() {
  const workspace = useContext(WorkspaceContext);
  const { api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled } = workspace;
  if (workspace.loadFailed) return <FamilyLoading {...workspace} />;
  return <AccountPanel {...{ api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled }} />;
}
