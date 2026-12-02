import { useState } from "react";
import { formatDate, formatNumber, dateValue, todayIn } from "../../utils/dates";
import { measurementHistoryPreviewSize, metrics, visibleMeasurementHistory } from "../../utils/measurements";
import { sanitizeMeasurement } from "../../utils/form-validation";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";

export function MeasurementEditor({ child, timezone, record, onSave, onCancel }) {
  const today = todayIn(timezone);
  return (
    <section className="sheet measurement-editor" aria-labelledby="measurement-title">
      <h2 id="measurement-title">{record ? "Koreksi pengukuran" : "Catat pengukuran"}</h2>
      <ActionForm className="record-form" action={onSave} submitLabel="Simpan pengukuran" requiredGroup={Object.keys(metrics)}
        actions={<button type="button" className="quiet" onClick={onCancel}>Batal</button>}>
        <Field label="Tanggal ukur" name="measured_on" type="date" min={dateValue(child.birth_date)} max={today}
          defaultValue={record ? dateValue(record.measured_on) : today} autoFocus required />
        {Object.entries(metrics).map(([field, metric]) => (
          <Field key={field} label={`${metric.label} (${metric.unit})`} name={field} type="number"
            min="0.01" max={metric.max} step="0.01" inputMode="decimal" defaultValue={record?.[field] ?? ""}
            onKeyDown={(event) => {
              if (!event.ctrlKey && !event.metaKey && /^[eE+-]$/.test(event.key)) event.preventDefault();
            }}
            onPaste={(event) => {
              const text = event.clipboardData.getData("text");
              const value = sanitizeMeasurement(text);
              if (text === value) return;
              event.preventDefault();
              if (value) event.currentTarget.ownerDocument.execCommand("insertText", false, value);
            }} />
        ))}
        <p>Isi setidaknya satu hasil ukur.</p>
      </ActionForm>
    </section>
  );
}

export function MeasurementHistory({ records, onEdit }) {
  const [expanded, setExpanded] = useState(false);
  const visibleRecords = visibleMeasurementHistory(records, expanded);
  return (
    <section className="sheet history" aria-labelledby="history-title">
      <div className="history-layout">
        <h2 id="history-title">Riwayat pengukuran</h2>
        {records.length === 0 && <p className="muted">Belum ada pengukuran.</p>}
        {records.length > 0 && (
          <div id="history-records">
            <table className="history-table" aria-labelledby="history-title">
              <thead><tr><th scope="col">Tanggal</th><th scope="col">Berat (kg)</th><th scope="col">Panjang (cm)</th>
                <th scope="col">Lingkar kepala (cm)</th><th scope="col">Tindakan</th></tr></thead>
              <tbody>
                {visibleRecords.map((record) => (
                  <tr key={record.id}>
                    <td>{formatDate.format(new Date(record.measured_on))}</td>
                    {Object.keys(metrics).map((field) => (
                      <td key={field}>{record[field] == null ? "—" : formatNumber.format(record[field])}</td>
                    ))}
                    <td><button className="quiet" type="button" onClick={() => onEdit(record)}>Koreksi</button></td>
                  </tr>
                ))}
              </tbody>
            </table>
            <ul className="history-cards" role="list">
              {visibleRecords.map((record) => (
                <li key={record.id}>
                  <div className="history-card-header">
                    <time dateTime={dateValue(record.measured_on)}>{formatDate.format(new Date(record.measured_on))}</time>
                    <button className="quiet" type="button" onClick={() => onEdit(record)}>Koreksi</button>
                  </div>
                  <dl>
                    {Object.entries(metrics).map(([field, metric]) => (
                      <div key={field}>
                        <dt>{metric.tab}</dt>
                        <dd>{record[field] == null ? "—" : `${formatNumber.format(record[field])} ${metric.unit}`}</dd>
                      </div>
                    ))}
                  </dl>
                </li>
              ))}
            </ul>
          </div>
        )}
        {records.length > measurementHistoryPreviewSize && (
          <button type="button" className="secondary history-toggle" aria-expanded={expanded} aria-controls="history-records"
            onClick={() => setExpanded((current) => !current)}>
            {expanded ? "Tampilkan lebih sedikit" : `Tampilkan semua (${records.length})`}
          </button>
        )}
      </div>
    </section>
  );
}
