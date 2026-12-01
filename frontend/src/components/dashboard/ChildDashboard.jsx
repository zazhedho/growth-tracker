import { useEffect, useRef, useState } from "react";
import { ageInMonths, todayIn } from "../../utils/dates";
import { metrics } from "../../utils/measurements";
import GrowthChart from "./GrowthChart";
import Milestones from "./Milestones";
import { LatestMeasurements, MeasurementEditor, MeasurementHistory } from "./Measurements";

export default function ChildDashboard({ child, timezone, api, onError, notify }) {
  const [data, setData] = useState(null);
  const [editing, setEditing] = useState(undefined);
  const [loadFailed, setLoadFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const recordButton = useRef(null);
  const path = "/children/" + child.id;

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
    const saved = await api(editing ? endpoint + "/" + editing.id : endpoint, editing ? "PUT" : "POST", input);
    setData((current) => ({
      ...current,
      records: [...current.records.filter((row) => row.id !== saved.id), saved]
        .sort((a, b) => a.measured_on.localeCompare(b.measured_on) || a.id.localeCompare(b.id)),
    }));
    closeEditor();
    notify("Pengukuran disimpan.");
  }

  async function saveMilestone(id, status) {
    await api(path + "/milestones/" + id, "PUT", { status });
    setData((current) => ({
      ...current,
      milestones: current.milestones.map((item) => item.id === id ? { ...item, status } : item),
    }));
    notify("Catatan perkembangan disimpan.");
  }

  const age = Math.floor(ageInMonths(child.birth_date, todayIn(timezone)));
  return (
    <article className="child-panel">
      <div className="child-header">
        <div><h1>{child.name}</h1><p className="child-age">{age <= 0 ? "Belum 1 bulan" : `${age} bulan`}</p></div>
        {data && <button ref={recordButton} type="button" onClick={() => setEditing(null)}>Catat pengukuran</button>}
      </div>
      {!data && (loadFailed ? <button type="button" onClick={() => {
        notify(null);
        setLoadFailed(false);
        setAttempt(attempt + 1);
      }}>Muat ulang catatan</button> : <p role="status">Memuat catatan anak…</p>)}
      {data && (
        <>
          <LatestMeasurements records={data.records} />
          {editing !== undefined && <MeasurementEditor key={editing?.id || "new"} {...{ child, timezone, onError }}
            record={editing} onSave={saveMeasurement} onCancel={closeEditor} />}
          <GrowthChart child={child} records={data.records}>
            <MeasurementHistory records={data.records} onEdit={setEditing} />
          </GrowthChart>
          <Milestones milestones={data.milestones} age={age} onSave={saveMilestone} onError={onError} />
        </>
      )}
    </article>
  );
}
