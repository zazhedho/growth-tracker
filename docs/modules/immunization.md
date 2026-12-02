# Immunization module

Family members share a child's immunization records. The active schedule and its source references come from the [IDAI catalog](../immunization/catalog-idai.md).

## Routes

Use the caller's own Bearer access token. Child and record path IDs are UUIDs.

| Method | Path | Success |
|---|---|---|
| GET | `/api/children/:child_id/immunizations` | `200` with the schedule, dose status, and records |
| POST | `/api/children/:child_id/immunizations` | `201` with an array of created records |
| PUT | `/api/children/:child_id/immunizations/:record_id` | `200` with the corrected record |
| DELETE | `/api/children/:child_id/immunizations/:record_id` | `204` |

Family membership grants read and write access. Admin and superadmin can read another child's schedule by
passing `?scope=all` with `immunization:list_any`. GET ignores `scope=all` without that permission.
Omitting `scope` or leaving it empty applies the membership check. Other values return `400`.
POST, PUT, and DELETE always require family membership.

Missing or invalid tokens return `401`. Impersonated accounts return `403`. Invalid UUIDs and
missing or inaccessible children or records return `404` with `data tidak ditemukan`.
Invalid input returns `400` with `periksa kembali data yang diisi`.

## Schedule response

The GET response's `data` contains `schedule` (name, source, year, URL), `next` (up to two doses),
`bands` (age bands with doses), `series_options` keyed by vaccine code, and `combinations`.
Dose rows include vaccine and series codes, dose number, occurrence, label, status, due date when known,
program and regional flags, source reference, and the record when given. A row waiting for a prior
dose includes `awaiting_dose`. A preview with `requires_series_choice` (a product series, or overlapping age series) needs a selection from
`series_options` and stays out of the next-dose list.

Statuses are `belum_waktunya`, `sudah_bisa`, `terlambat`, `lewat_batas`, `sudah`, and
`tidak_diperlukan`. The next-dose list prioritizes late doses, then due doses, then upcoming doses with
a date. A dose with no timing is optional. It has no due date and stays out of the next-dose list.
It becomes `sudah_bisa` once its prior dose is recorded and stays eligible until recorded.

Dates use `YYYY-MM-DD`. The app time zone determines today. The IDAI schedule uses 30 days per month
and 365 days per year for calculating due dates.

## Record input

POST and PUT accept the following fields.

| Field | Type | Meaning |
|---|---|---|
| `given_on` | string | Required date, from the child's birth through today. The date must preserve the order of recorded doses in the series. |
| `place` | string or null | `posyandu`, `puskesmas`, `klinik`, `rumah_sakit`, or `lainnya`. |
| `note` | string or null | Up to 200 characters. |

For a single dose, POST also requires `vaccine_code` and `dose_number`. Dose number can be 0 for a birth
dose. `occurrence` defaults to 1 and increments for repeats. Provide `series_code` for products with
multiple options and no default, or when more than one age-based series fits (HPV from 15 years).
Age-based series use the child's age on the first dose's `given_on`.
A chosen series is kept until that vaccine's last record is deleted.

For a combination, POST takes `combination_code` in place of the single-dose fields. It records the
next eligible dose of each component in one transaction. Components with no eligible dose are skipped.
A combination with no eligible components returns `400`. Heksavalen uses the catalog's
`dtpa-2-4-6` series for components with no saved choice. For MMRV, supply the varicella
`series_code` when the child has no saved varicella choice.

PUT corrects the date, place, and note on the specified record. Omitted or null place and note clear
their values. A new date for the first dose of an age-based series must stay within that series' age
range. Records include the account IDs in `created_by` and `updated_by`.

Ini catatan, tidak menggantikan saran dokter.
