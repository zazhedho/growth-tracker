import { useId, useState } from "react";

const statuses = { seen: "Sudah terlihat", not_seen: "Belum terlihat", unobserved: "Belum diamati" };

export default function Milestones({ milestones, age, onSave, onError }) {
  const bands = [...new Map(milestones.map((item) => [
    item.age_from, `${item.age_from}–${item.age_until} bulan`,
  ])).entries()];
  const [band, setBand] = useState(() => bands.findLast(([start]) => start <= age)?.[0] ?? 0);

  return (
    <section className="sheet" aria-labelledby="milestone-title">
      <div className="section-header">
        <h2 id="milestone-title">Perkembangan</h2>
        <label>Rentang usia
          <select value={band} onChange={(event) => setBand(Number(event.target.value))}>
            {bands.map(([start, label]) => <option key={start} value={start}>{label}</option>)}
          </select>
        </label>
      </div>
      <ul className="milestones">
        {milestones.filter((item) => item.age_from === band).map((item, index) => (
          <MilestoneItem key={item.id} item={item} number={index + 1} onSave={onSave} onError={onError} />
        ))}
      </ul>
      <p className="muted">Catatan pengamatan untuk dibawa saat konsultasi.{" "}
        <a href="https://kesprimkom.kemkes.go.id/konten/146/143/0/buku-kesehatan-ibu-dan-anak-kia"
          target="_blank" rel="noreferrer">Buku KIA 2024</a>
      </p>
    </section>
  );
}

function MilestoneItem({ item, number, onSave, onError }) {
  const labelId = useId();
  const [saving, setSaving] = useState(false);
  const [marked, setMarked] = useState(false);

  async function change(event) {
    if (saving) return;
    setSaving(true);
    try {
      await onSave(item.id, event.target.value);
      setMarked(true);
    } catch (error) {
      onError(error);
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
          {Object.entries(statuses).map(([value, label]) => (
            <label key={value}>
              <input type="radio" name={labelId} value={value} checked={item.status === value}
                aria-disabled={saving} onChange={change} />
              {label}
            </label>
          ))}
        </div>
        {saving && <span className="milestone-saving" role="status">Sedang menyimpan…</span>}
      </div>
    </li>
  );
}
