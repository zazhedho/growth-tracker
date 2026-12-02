import { useEffect, useRef, useState } from "react";
import { ageInMonths, formatDate, todayIn } from "../../utils/dates";
import { characterFor } from "../../utils/characters";
import { growthNote, metrics } from "../../utils/measurements";
import { SectionLoadError } from "../common/Feedback";
import AddChildDialog from "./AddChildDialog";
import ChildHeader from "./ChildHeader";
import GrowthChart from "./GrowthChart";
import Milestones from "./Milestones";
import { LatestMeasurements, MeasurementEditor, MeasurementHistory } from "./Measurements";

export default function ChildDashboard({ child, canDeleteChild, onChildUpdated, onChildDeleted, timezone, api, notify }) {
  const [data, setData] = useState(null);
  const [curves, setCurves] = useState(undefined);
  const [editing, setEditing] = useState(undefined);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [curvesAttempt, setCurvesAttempt] = useState(0);
  const [editingProfile, setEditingProfile] = useState(false);
  const recordButton = useRef(null);
  const path = "/children/" + child.id;

  useEffect(() => {
    const controller = new AbortController();
    fetch("/who-curves.json", { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error(`WHO curves request failed (${response.status})`);
        return response.json();
      }).then(setCurves).catch(() => {
        if (!controller.signal.aborted) setCurves(null);
      });
    return () => controller.abort();
  }, [curvesAttempt]);

  useEffect(() => {
    let active = true;
    Promise.all([api(path + "/measurements"), api(path + "/milestones")])
      .then(([records, milestones]) => {
        if (active) setData({ records, milestones });
      }).catch((error) => {
        if (!active) return;
        setLoadFailed(error.name !== "AbortError");
      });
    return () => { active = false; };
  }, [api, path, attempt]);

  function retryCurves() {
    setCurves(undefined);
    setCurvesAttempt((current) => current + 1);
  }

  function retryRecords() {
    setLoadFailed(false);
    setAttempt((current) => current + 1);
  }

  function closeEditor() {
    setEditing(undefined);
    recordButton.current?.focus();
  }

  async function saveProfile(data) {
    const saved = await api(path, { method: "PUT", data });
    onChildUpdated(saved);
  }

  async function saveMeasurement(input) {
    const endpoint = path + "/measurements";
    for (const field of Object.keys(metrics)) input[field] = input[field] ? Number(input[field]) : null;
    const saved = await api(editing ? endpoint + "/" + editing.id : endpoint, {
      method: editing ? "PUT" : "POST", data: input,
    });
    setData((current) => ({
      ...current,
      records: [...current.records.filter((row) => row.id !== saved.id), saved]
        .sort((a, b) => a.measured_on.localeCompare(b.measured_on) || a.id.localeCompare(b.id)),
    }));
    closeEditor();
    notify("Pengukuran disimpan.");
  }

  async function saveMilestone(id, status) {
    await api(path + "/milestones/" + id, { method: "PUT", data: { status } });
    setData((current) => ({
      ...current,
      milestones: current.milestones.map((item) => item.id === id ? { ...item, status } : item),
    }));
    notify("Catatan perkembangan disimpan.");
  }

  const character = characterFor(child.id);
  const latest = data?.records.at(-1);
  const note = growthNote(child, latest, curves);
  const today = todayIn(timezone);
  return (
    <article className={`child-panel ribbon-${character.ribbon}`}>
      <ChildHeader {...{ child, character, today }}
        action={<div className="child-header-actions">
          {data && <button ref={recordButton} type="button" onClick={() => setEditing(null)}>Catat pengukuran</button>}
          <button type="button" className="secondary" aria-haspopup="dialog" onClick={() => setEditingProfile(true)}>Ubah data anak</button>
        </div>}>
        {latest ? <p className="growth-note">
          {note || (curves && "Perbandingan WHO belum tersedia.")}
          <time className="muted" dateTime={latest.measured_on.slice(0, 10)}>
            {formatDate.format(new Date(latest.measured_on))}
          </time>
        </p> : data && <p className="muted">Belum ada pengukuran.</p>}
      </ChildHeader>
      {editingProfile && <AddChildDialog {...{ child, timezone }} saveChild={saveProfile}
        onClose={() => setEditingProfile(false)} onDeleted={onChildDeleted}
        deleteChild={canDeleteChild ? () => api(path, { method: "DELETE" }) : undefined} />}
      {loadFailed && <SectionLoadError onRetry={retryRecords}>Catatan anak belum bisa dimuat.</SectionLoadError>}
      {!data && !loadFailed && <output className="status-text">Memuat catatan anak…</output>}
      {data && (
        <>
          {editing !== undefined && <MeasurementEditor key={editing?.id || "new"} {...{ child, timezone }}
            record={editing} onSave={saveMeasurement} onCancel={closeEditor} />}
          <div className="growth-grid">
            <GrowthChart child={child} records={data.records} curves={curves} tone={character.tone} retryCurves={retryCurves} />
            <section className="sheet reading-panel" aria-labelledby="latest-title">
              <h2 id="latest-title">Ukuran terakhir</h2>
              <LatestMeasurements records={data.records} />
              <MeasurementHistory records={data.records} onEdit={setEditing} />
            </section>
          </div>
          <Milestones milestones={data.milestones} age={ageInMonths(child.birth_date, today)} onSave={saveMilestone} />
        </>
      )}
    </article>
  );
}
