import { useLayoutEffect, useRef, useState } from "react";
import { dateValue } from "../../utils/dates";
import { combinationDoses, combinationOptions, doseLabel } from "../../utils/immunization";
import ActionForm from "../common/ActionForm";
import Field from "../common/Field";

const places = {
  posyandu: "Posyandu",
  puskesmas: "Puskesmas",
  klinik: "Klinik",
  rumah_sakit: "Rumah sakit",
  lainnya: "Lainnya",
};

function formPayload(fields, dose, combination, series) {
  const data = { given_on: fields.given_on, place: fields.place || null, note: fields.note.trim() || null };
  if (dose.record) return data;
  const product = series ? { series_code: series } : {};
  if (combination) return { ...data, ...product, combination_code: combination.code };
  return {
    ...data, ...product, vaccine_code: dose.vaccine_code, dose_number: dose.dose_number, occurrence: dose.occurrence,
  };
}

function CombinationPreview({ doses }) {
  return (
    <output className="immunization-preview">
      {doses.length ? <>
        <strong>Dosis yang akan dicatat</strong>
        <span className="immunization-preview-list" role="list">
          {doses.map((dose) => <span key={dose.vaccine_code} role="listitem">{doseLabel(dose)}</span>)}
        </span>
      </> : "Tidak ada dosis yang bisa dicatat pada tanggal ini."}
    </output>
  );
}

export default function ImmunizationDialog({ child, dose, view, today, onSave, onClose, onError }) {
  const dialog = useRef(null);
  const [error, setError] = useState("");
  const [given, setGiven] = useState(dose.record?.given_on ?? today);
  const [combinationCode, setCombinationCode] = useState("");
  const [series, setSeries] = useState("");
  const birth = dateValue(child.birth_date);
  const combinations = dose.record ? [] : combinationOptions(view, dose.vaccine_code);
  const combination = combinations.find(({ code }) => code === combinationCode);
  const productVaccine = combinationCode === "mmrv" ? "varicella" : dose.vaccine_code;
  const needsProduct = combination ? combinationCode === "mmrv" : dose.requires_series_choice;
  const products = needsProduct ? view.series_options?.[productVaccine] ?? [] : [];
  const waitingForProduct = products.length > 0 && !series;
  const preview = combination && !waitingForProduct ? combinationDoses(view, combination, birth, given, series) : null;

  useLayoutEffect(() => {
    if (!dialog.current.open) dialog.current.showModal();
  }, []);

  async function submit(fields) {
    setError("");
    await onSave(formPayload(fields, dose, combination, series));
    dialog.current?.close();
  }

  function reportError(failure) {
    if (failure.name === "AbortError") return;
    if (dialog.current?.open) setError(failure.message);
    else onError(failure);
  }

  return (
    <dialog ref={dialog} className="sheet child-dialog immunization-dialog" aria-labelledby="immunization-dialog-title"
      onClose={onClose} onCancel={(event) => {
        if (event.currentTarget.querySelector("form[aria-busy=true]")) event.preventDefault();
      }}>
      <h2 id="immunization-dialog-title">{dose.record ? "Ubah catatan imunisasi" : "Tandai sudah imunisasi"}</h2>
      <p className="immunization-dialog-dose">{dose.vaccine_name} · {doseLabel(dose)}</p>
      {error && <p className="notice error" role="alert">{error}</p>}
      <ActionForm action={submit} onError={reportError} submitLabel="Simpan catatan"
        submitDisabled={preview?.length === 0}
        actions={<button type="button" className="secondary" onClick={() => dialog.current?.close()}>Batal</button>}>
        <Field label="Tanggal pemberian" name="given_on" type="date" min={birth} max={today}
          value={given} onChange={(event) => setGiven(event.target.value)} required />
        {combinations.length > 0 && <Field label="Vaksin kombinasi" name="combination_code" value={combinationCode}
          onChange={(event) => { setCombinationCode(event.target.value); setSeries(""); }}>
          <option value="">Satu vaksin</option>
          {combinations.map(({ code, label }) => <option key={code} value={code}>{label}</option>)}
        </Field>}
        {products.length > 0 && <Field label={combination ? "Produk Varisela" : "Produk / seri vaksin"}
          name="series_code" value={series} onChange={(event) => setSeries(event.target.value)} required>
          <option value="">Pilih produk / seri</option>
          {products.map(({ code, label }) => <option key={code} value={code}>{label}</option>)}
        </Field>}
        {preview && <CombinationPreview doses={preview} />}
        <Field label="Tempat pemberian" name="place" defaultValue={dose.record?.place ?? ""}>
          <option value="">Pilih tempat (opsional)</option>
          {Object.entries(places).map(([code, label]) => <option key={code} value={code}>{label}</option>)}
        </Field>
        <Field label="Catatan (opsional)" name="note" maxLength={200} defaultValue={dose.record?.note ?? ""} />
      </ActionForm>
    </dialog>
  );
}
