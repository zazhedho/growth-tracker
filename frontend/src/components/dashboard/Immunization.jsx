import { useEffect, useRef, useState } from "react";
import { characterFor } from "../../utils/characters";
import { formatDate, todayIn } from "../../utils/dates";
import { doseLabel, doseTiming, statusMeta } from "../../utils/immunization";
import useConfirm from "../common/ConfirmDialog";
import { SectionLoadError } from "../common/Feedback";
import ChildHeader from "./ChildHeader";
import ImmunizationDialog from "./ImmunizationDialog";

const statusIcons = {
  clock: "M19 10a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM10 5v5l3 2",
  calendar: "M3 5h14v12H3zM6 3v4m8-4v4M3 9h14m-10 4 2 2 4-4",
  attention: "M10 2 1 17h18zM10 7v4m0 3h.01",
  cross: "M19 10a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM7 7l6 6m0-6-6 6",
  check: "m3 10 4 4 10-9",
  minus: "M19 10a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM6 10h8",
};

function StatusChip({ status }) {
  const { label, icon, tone } = statusMeta(status);
  return (
    <span className={`immunization-status immunization-status-${tone}`}>
      <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6"
        strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
        <path d={statusIcons[icon]} />
      </svg>
      {label}
    </span>
  );
}

function DoseTags({ dose }) {
  return <>
    {dose.is_program && <span className="immunization-tag">Program pemerintah</span>}
    {dose.is_regional && <span className="immunization-region">Daerah endemis</span>}
  </>;
}

function doseKey(dose) {
  return `${dose.vaccine_code}-${dose.dose_number}-${dose.occurrence}`;
}

function DoseDate({ date }) {
  return <time dateTime={date}>{formatDate.format(new Date(date))}</time>;
}

function DoseActions({ dose, onEdit, onRemove, busy }) {
  if (dose.status === "tidak_diperlukan") return null;
  if (dose.awaiting_dose > 0) {
    return <p className="immunization-actions muted">Bisa ditandai setelah dosis {dose.awaiting_dose} dicatat</p>;
  }
  return (
    <div className="immunization-actions">
      <button className={dose.record ? "secondary" : "secondary immunization-record"} type="button"
        aria-haspopup="dialog" aria-disabled={busy}
        aria-label={`${dose.record ? "Ubah" : "Tandai sudah"} ${doseLabel(dose)}`}
        onClick={(event) => onEdit(dose, event.currentTarget)}>
        {dose.record ? "Ubah" : <>
          <span className="immunization-record-full">Tandai sudah</span>
          <span className="immunization-record-compact">
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.6"
              strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
              <path d={statusIcons.check} />
            </svg>
            Catat
          </span>
        </>}
      </button>
      {dose.record && <button className="quiet" type="button" aria-haspopup="dialog" aria-disabled={busy}
        aria-label={`Hapus tanda ${doseLabel(dose)}`} onClick={(event) => onRemove(dose, event.currentTarget)}>Hapus tanda</button>}
    </div>
  );
}

function NextDoses({ doses, ...actions }) {
  return (
    <section className="sheet immunization-next" aria-labelledby="immunization-next-title">
      <h2 id="immunization-next-title">Berikutnya</h2>
      {doses.length > 0 ? <ul>
        {doses.map((dose) => (
          <li className="immunization-next-dose" key={doseKey(dose)}>
            <div className="immunization-details">
              <strong>{doseLabel(dose)}</strong>
              <p className="muted">{dose.vaccine_name} · <DoseDate date={dose.due_on} /></p>
              <div className="immunization-tags"><StatusChip status={dose.status} /><DoseTags dose={dose} /></div>
            </div>
            <DoseActions dose={dose} {...actions} />
          </li>
        ))}
      </ul> : <p className="muted">Belum ada jadwal berikutnya.</p>}
    </section>
  );
}

function DoseRow({ dose, index, birth, ...actions }) {
  return (
    <li className="immunization-row">
      <span className={`milestone-ribbon ${dose.record ? "seen" : "not_seen"}`} aria-hidden="true">{index + 1}</span>
      <div className="immunization-details">
        <strong>{doseLabel(dose)}</strong>
        <p className="muted">{dose.vaccine_name} · {doseTiming(dose, birth)}</p>
        {dose.record && <p className="muted">Diberikan <DoseDate date={dose.record.given_on} /></p>}
      </div>
      <div className="immunization-tags"><StatusChip status={dose.status} /><DoseTags dose={dose} /></div>
      <DoseActions dose={dose} {...actions} />
    </li>
  );
}

function Schedule({ view, child, ...actions }) {
  return <>
    <NextDoses doses={view.next} {...actions} />
    <div className="immunization-bands">
      {view.bands.map(({ label, doses }, index) => (
        <section className="sheet" key={label} aria-labelledby={`immunization-band-${index}`}>
          <h2 id={`immunization-band-${index}`}>{label}</h2>
          <ol className="immunization-rows">
            {doses.map((dose, row) => <DoseRow key={doseKey(dose)} index={row} birth={child.birth_date}
              dose={dose} {...actions} />)}
          </ol>
        </section>
      ))}
      {view.bands.length === 0 && <p className="muted">Belum ada jadwal imunisasi.</p>}
    </div>
    <footer className="immunization-source muted">
      <p>Sumber: {view.schedule.url?.startsWith("https://") ? <a href={view.schedule.url}>{view.schedule.source}</a> : view.schedule.source}</p>
      <p>Ini catatan, tidak menggantikan saran dokter.</p>
    </footer>
  </>;
}

export default function Immunization({ child, timezone, api, onError, notify }) {
  const [view, setView] = useState(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [refreshing, setRefreshing] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [editing, setEditing] = useState(null);
  const [confirm, confirmDialog] = useConfirm();
  const heading = useRef(null);
  const refreshTrigger = useRef(null);
  const today = todayIn(timezone);
  const character = characterFor(child.id);
  const path = "/children/" + child.id + "/immunizations";

  useEffect(() => {
    let active = true;
    api(path).then((data) => {
      if (active) {
        setView(data);
        setRefreshing(false);
      }
    }).catch((error) => {
      if (!active || error.name === "AbortError") return;
      setFailed(true);
      setRefreshing(false);
    });
    return () => { active = false; };
  }, [api, path, attempt]);

  useEffect(() => {
    if (refreshing || !refreshTrigger.current) return;
    const trigger = refreshTrigger.current;
    refreshTrigger.current = null;
    if (!trigger.isConnected && document.activeElement === document.body) heading.current?.focus();
  }, [refreshing]);

  function restoreFocus(trigger) {
    requestAnimationFrame(() => {
      if (trigger.isConnected) trigger.focus();
      else heading.current?.focus();
    });
  }

  function refresh(trigger) {
    refreshTrigger.current = trigger;
    setFailed(false);
    setRefreshing(true);
    setAttempt((current) => current + 1);
  }

  function openEditor(dose, trigger) {
    if (!refreshing && !failed && !removing) setEditing({ dose, trigger });
  }

  async function save(data) {
    const record = editing.dose.record;
    await api(record ? path + "/" + record.id : path, { method: record ? "PUT" : "POST", data });
    notify("Catatan imunisasi disimpan.");
    refresh(editing.trigger);
  }

  async function remove(dose, trigger) {
    if (refreshing || failed || removing) return;
    if (!await confirm({
      title: "Hapus tanda imunisasi?",
      message: `Catatan pemberian ${doseLabel(dose)} akan dihapus.`,
      confirmLabel: "Hapus tanda",
    })) return;
    setRemoving(true);
    try {
      await api(path + "/" + dose.record.id, { method: "DELETE" });
      notify("Tanda imunisasi dihapus.");
      refresh(trigger);
    } catch (error) {
      onError(error);
    } finally {
      setRemoving(false);
    }
  }

  return (
    <article className={`child-panel immunization-panel ribbon-${character.ribbon}`}>
      <ChildHeader {...{ child, character, today }}>
        <h2 ref={heading} tabIndex={-1}>Imunisasi</h2>
      </ChildHeader>
      {failed && <SectionLoadError onRetry={(event) => refresh(event.currentTarget)}>
        Jadwal imunisasi belum bisa dimuat.
      </SectionLoadError>}
      {!failed && !view && <output className="status-text">Memuat jadwal imunisasi…</output>}
      {view && <Schedule {...{ view, child }} onEdit={openEditor} onRemove={remove} busy={refreshing || failed || removing} />}
      {editing && <ImmunizationDialog {...{ child, view, today }} dose={editing.dose} onSave={save}
        onClose={() => { restoreFocus(editing.trigger); setEditing(null); }} />}
      {confirmDialog}
    </article>
  );
}
