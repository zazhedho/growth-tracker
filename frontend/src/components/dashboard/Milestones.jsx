import { useId, useState } from "react";
import { defaultBand, milestoneBands } from "../../utils/milestones";

const statuses = {
  seen: ["Sudah terlihat", "Terlihat"],
  not_seen: ["Belum terlihat", "Belum"],
  unobserved: ["Belum diamati", "Belum diamati"],
};

export default function Milestones({ milestones, age, onSave }) {
  const bands = milestoneBands(milestones);
  const [band, setBand] = useState(() => defaultBand(milestones, age));

  return (
    <section className="sheet" aria-labelledby="milestone-title">
      <div className="section-header">
        <h2 id="milestone-title">Perkembangan</h2>
        <label>Rentang usia{" "}
          <select value={band} onChange={(event) => setBand(Number(event.target.value))}>
            {bands.map(([start, label]) => <option key={start} value={start}>{label}</option>)}
          </select>
        </label>
      </div>
      <ul className="milestones">
        {milestones.filter((item) => item.age_from === band).map((item, index) => (
          <MilestoneItem key={item.id} item={item} number={index + 1} onSave={onSave} />
        ))}
      </ul>
      <p className="muted">Catatan pengamatan untuk dibawa saat konsultasi.{" "}
        <a href="https://kesprimkom.kemkes.go.id/konten/146/143/0/buku-kesehatan-ibu-dan-anak-kia"
          target="_blank" rel="noreferrer">Buku KIA 2024</a>
      </p>
    </section>
  );
}

function MilestoneItem({ item, number, onSave }) {
  const labelId = useId();
  const [saving, setSaving] = useState(false);
  const [marked, setMarked] = useState(false);
  const [failure, setFailure] = useState("");

  async function change(event) {
    if (saving) return;
    setFailure("");
    setSaving(true);
    try {
      await onSave(item.id, event.target.value);
      setMarked(true);
    } catch (error) {
      if (error.name !== "AbortError") setFailure(error.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <li aria-busy={saving}>
      <span key={item.status} data-marked={marked} className={`milestone-ribbon ${item.status}`}>{number}</span>
      <div className="milestone-details">
        <span id={labelId}>{item.label}</span>
        <div className="metric-tabs" role="radiogroup" aria-labelledby={labelId} aria-disabled={saving}>
          {Object.entries(statuses).map(([value, [label, shortLabel]]) => (
            <label key={value}>
              <input type="radio" name={labelId} value={value} checked={item.status === value}
                aria-label={label} aria-disabled={saving} onChange={change} />
              <span className="desktop-copy" aria-hidden="true">{label}</span>
              <span className="mobile-copy" aria-hidden="true">{shortLabel}</span>
            </label>
          ))}
        </div>
        {saving && <output className="milestone-saving">Sedang menyimpan…</output>}
        {failure && <p className="field-error" role="alert">{failure}</p>}
      </div>
    </li>
  );
}
