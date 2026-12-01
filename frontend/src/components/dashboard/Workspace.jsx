"use client";

import Link from "next/link";
import { createContext, useContext, useEffect, useRef, useState } from "react";
import { readPreference, writePreference } from "../../utils/navigation";
import AccountPanel from "../auth/AccountPanel";
import ActionForm from "../common/ActionForm";
import AddChildDialog from "./AddChildDialog";
import ChildDashboard from "./ChildDashboard";
import FamilyPanel from "./FamilyPanel";
import FamilySidebar from "./FamilySidebar";

const WorkspaceContext = createContext(null);
const sidebarKey = "growth-sidebar";
const familyKey = "growth-family";

export default function Workspace({ api, changePassword, invitation, onInvitationAccepted, onError, notify, status,
  signOut, loggingOut, children: page }) {
  const [collapsed, setCollapsed] = useState(() => readPreference(window, "localStorage", sidebarKey) === "collapsed");
  const [families, setFamilies] = useState(null);
  const [selectedFamily, setSelectedFamily] = useState(() => readPreference(window, "sessionStorage", familyKey));
  const [timezone, setTimezone] = useState(null);
  const [sessionsEnabled, setSessionsEnabled] = useState(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [childLoad, setChildLoad] = useState(null);
  const [childAttempt, setChildAttempt] = useState(0);
  const [selectedChildren, setSelectedChildren] = useState({});
  const [dialogTrigger, setDialogTrigger] = useState(null);
  const addChildButton = useRef(null);

  useEffect(() => {
    let active = true;
    Promise.all([api("/families"), api("/growth/settings", "GET", undefined, false)])
      .then(([entries, settings]) => {
        if (!active) return;
        setTimezone(settings.timezone);
        setSessionsEnabled(Boolean(settings.sessions));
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
  const familyId = family?.id;
  const childKey = "growth-child-" + familyId;
  const childLoadForFamily = childLoad?.familyId === familyId ? childLoad : null;
  const children = childLoadForFamily?.entries;
  const selectedChild = selectedChildren[familyId] ?? (familyId && readPreference(window, "sessionStorage", childKey));
  const child = children?.find((entry) => entry.id === selectedChild) || children?.[0];

  useEffect(() => {
    if (!familyId) return;
    let active = true;
    api("/families/" + familyId + "/children")
      .then((entries) => { if (active) setChildLoad({ familyId, entries }); })
      .catch((error) => {
        if (!active || error.name === "AbortError") return;
        setChildLoad({ familyId, failed: true });
        onError(error);
      });
    return () => { active = false; };
  }, [api, familyId, childAttempt, onError]);

  function toggleSidebar() {
    const next = !collapsed;
    setCollapsed(next);
    writePreference(window, "localStorage", sidebarKey, next ? "collapsed" : "expanded");
  }

  function onSelectFamily(id) {
    if (id !== familyId) {
      setChildLoad(null);
      setSelectedFamily(id);
    }
    writePreference(window, "sessionStorage", familyKey, id);
  }

  function onSelectChild(id) {
    setSelectedChildren((current) => ({ ...current, [familyId]: id }));
    writePreference(window, "sessionStorage", childKey, id);
  }

  function retryFamilies() {
    notify(null);
    setLoadFailed(false);
    setAttempt(attempt + 1);
  }

  function retryChildren() {
    notify(null);
    setChildLoad(null);
    setChildAttempt(childAttempt + 1);
  }

  async function createFamily(data) {
    const created = await api("/families", "POST", data);
    setFamilies((entries) => [...entries, created]);
    onSelectFamily(created.id);
    notify(null);
  }

  async function acceptInvitation() {
    const joined = await api("/family-invitations/accept", "POST", { token: invitation });
    onInvitationAccepted();
    setFamilies(await api("/families"));
    onSelectFamily(joined.family_id);
    notify("Berhasil bergabung ke keluarga.");
  }

  async function createChild(data) {
    const created = await api("/families/" + familyId + "/children", "POST", data);
    setChildLoad((current) => current?.familyId === familyId && current.entries
      ? { familyId, entries: [...current.entries.filter((entry) => entry.id !== created.id), created] }
      : current);
    onSelectChild(created.id);
    notify(null);
  }

  function openAddChild(event) {
    setDialogTrigger(event.currentTarget);
  }

  function closeAddChild() {
    const focusTarget = dialogTrigger?.isConnected ? dialogTrigger : addChildButton.current;
    focusTarget?.focus();
    setDialogTrigger(null);
  }

  const workspace = {
    api, changePassword, onError, notify, signOut, loggingOut, families, family, timezone, sessionsEnabled, children, child, loadFailed,
    childLoadFailed: childLoadForFamily?.failed, retryFamilies, retryChildren, createFamily, onSelectFamily, openAddChild,
  };

  return (
    <div id="workspace" className="workspace" data-collapsed={collapsed}>
      <FamilySidebar {...{
        families, family, children, child, timezone, onSelectFamily, onSelectChild, collapsed, toggleSidebar,
        openAddChild, signOut, loggingOut, addChildButton,
      }} />
      <main className="workspace-content">
        {status}
        {families && invitation && <ActionForm className="invitation-banner" action={acceptInvitation} onError={onError}
          submitLabel="Terima undangan">
          <p>Kamu membuka tautan undangan keluarga.</p>
        </ActionForm>}
        <WorkspaceContext.Provider value={workspace}>{page}</WorkspaceContext.Provider>
        {dialogTrigger && family && <AddChildDialog {...{ createChild, timezone, onError }} onClose={closeAddChild} />}
      </main>
    </div>
  );
}

function FamilyLoading({ loadFailed, retryFamilies }) {
  return loadFailed ? <button type="button" onClick={retryFamilies}>Coba lagi</button>
    : <p role="status">Memuat ruang keluarga…</p>;
}

export function RecordsPage() {
  const workspace = useContext(WorkspaceContext);
  const { api, onError, notify, families, family, timezone, children, child, childLoadFailed, retryChildren, openAddChild } = workspace;
  if (!families || !timezone) return <FamilyLoading {...workspace} />;
  if (child) return <ChildDashboard key={child.id} {...{ child, timezone, api, onError, notify }} />;
  return (
    <section className="empty-panel">
      <h1>{family ? "Tambah profil anak" : "Mulai catatan keluarga"}</h1>
      {family && !children && !childLoadFailed && <p role="status">Memuat profil anak…</p>}
      {childLoadFailed && <button type="button" onClick={retryChildren}>Muat profil anak</button>}
      {family && children?.length === 0 && <>
        <p>Tambahkan profil anak untuk mulai mencatat pengukuran dan perkembangannya.</p>
        <button type="button" aria-haspopup="dialog" onClick={openAddChild}>Tambah anak</button>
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
  return workspace.families ? <FamilyPanel {...workspace} /> : <FamilyLoading {...workspace} />;
}

export function AccountPage() {
  const { api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled } = useContext(WorkspaceContext);
  return <AccountPanel {...{ api, changePassword, onError, notify, signOut, loggingOut, sessionsEnabled }} />;
}
