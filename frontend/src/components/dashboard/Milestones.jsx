import { useState } from "react";

const statuses = { unobserved: "Belum diamati", seen: "Sudah terlihat", not_seen: "Belum terlihat" };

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
        {milestones.filter((item) => item.age_from === band).map((item) => (
          <MilestoneItem key={item.id} item={item} onSave={onSave} onError={onError} />
        ))}
      </ul>
      <p className="muted">Catatan pengamatan untuk dibawa saat konsultasi.{" "}
        <a href="https://kesprimkom.kemkes.go.id/konten/146/143/0/buku-kesehatan-ibu-dan-anak-kia"
          target="_blank" rel="noreferrer">Buku KIA 2024</a>
      </p>
    </section>
  );
}

function MilestoneItem({ item, onSave, onError }) {
  const [saving, setSaving] = useState(false);

  async function change(event) {
    setSaving(true);
    try {
      await onSave(item.id, event.target.value);
    } catch (error) {
      onError(error);
    } finally {
      setSaving(false);
    }
  }

  return (
    <li>
      <label>{item.label}
        <select value={item.status} disabled={saving} onChange={change}>
          {Object.entries(statuses).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </select>
      </label>
    </li>
  );
}
