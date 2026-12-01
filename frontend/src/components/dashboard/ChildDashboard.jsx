import { useEffect, useRef, useState } from "react";
import { ageInMonths, formatAge, formatBirthDate, formatDate, todayIn } from "../../utils/dates";
import { characterFor } from "../../utils/characters";
import { growthNote, metrics } from "../../utils/measurements";
import AnimalFace from "../common/AnimalFace";
import GrowthChart from "./GrowthChart";
import Milestones from "./Milestones";
import { LatestMeasurements, MeasurementEditor, MeasurementHistory } from "./Measurements";

export default function ChildDashboard({ child, timezone, api, onError, notify }) {
  const [data, setData] = useState(null);
  const [curves, setCurves] = useState(undefined);
  const [editing, setEditing] = useState(undefined);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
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
  }, []);

  useEffect(() => {
    let active = true;
    Promise.all([api(path + "/measurements"), api(path + "/milestones")])
      .then(([records, milestones]) => {
        if (active) setData({ records, milestones });
      }).catch((error) => {
        if (!active) return;
        setLoadFailed(error.name !== "AbortError");
        onError(error);
      });
    return () => { active = false; };
  }, [api, path, attempt, onError]);

  function closeEditor() {
    setEditing(undefined);
    recordButton.current?.focus();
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
  const age = formatAge(child.birth_date, today);
  return (
    <article className={`child-panel ribbon-${character.ribbon}`}>
      <div className="child-header">
        <div className="child-heading">
          <h1 className="name-plate">{child.name}</h1>
          <div className="child-meta">
            <span className="chip">Lahir {formatBirthDate(child.birth_date)}</span>
            <span>{age}</span>
          </div>
          {latest ? <p className="growth-note">
            {note || (curves !== undefined && "Perbandingan WHO belum tersedia.")}
            <time className="muted" dateTime={latest.measured_on.slice(0, 10)}>
              {formatDate.format(new Date(latest.measured_on))}
            </time>
          </p> : data && <p className="muted">Belum ada pengukuran.</p>}
        </div>
        <span className="character-portrait child-portrait" aria-hidden="true"><AnimalFace animal={character.animal} /></span>
        {data && <button ref={recordButton} type="button" onClick={() => setEditing(null)}>Catat pengukuran</button>}
      </div>
      {!data && (loadFailed ? <button type="button" onClick={() => {
        notify(null);
        setLoadFailed(false);
        setAttempt(attempt + 1);
      }}>Muat ulang catatan</button> : <output className="status-text">Memuat catatan anak…</output>)}
      {data && (
        <>
          {editing !== undefined && <MeasurementEditor key={editing?.id || "new"} {...{ child, timezone, onError }}
            record={editing} onSave={saveMeasurement} onCancel={closeEditor} />}
          <div className="growth-grid">
            <GrowthChart child={child} records={data.records} curves={curves} tone={character.tone} onError={onError} />
            <section className="sheet reading-panel" aria-labelledby="latest-title">
              <h2 id="latest-title">Ukuran terakhir</h2>
              <LatestMeasurements records={data.records} />
              <MeasurementHistory records={data.records} onEdit={setEditing} />
            </section>
          </div>
          <Milestones milestones={data.milestones} age={ageInMonths(child.birth_date, today)} onSave={saveMilestone} onError={onError} />
        </>
      )}
    </article>
  );
}
