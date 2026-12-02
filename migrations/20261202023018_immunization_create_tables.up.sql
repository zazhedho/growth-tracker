CREATE TABLE IF NOT EXISTS immunization_units (unit TEXT PRIMARY KEY);

INSERT INTO immunization_units (unit) VALUES ('day'), ('week'), ('month'), ('year')
ON CONFLICT (unit) DO NOTHING;

CREATE TABLE IF NOT EXISTS immunization_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    source TEXT NOT NULL,
    source_url TEXT NOT NULL,
    published_year INT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE UNIQUE INDEX IF NOT EXISTS immunization_schedules_one_active
    ON immunization_schedules (is_active) WHERE is_active;

CREATE TABLE IF NOT EXISTS immunization_vaccines (
    schedule_id UUID NOT NULL REFERENCES immunization_schedules(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    is_program BOOLEAN NOT NULL,
    is_regional BOOLEAN NOT NULL,
    notes TEXT,
    alternative_group TEXT,
    sort_order INT NOT NULL,
    PRIMARY KEY (schedule_id, code)
);

CREATE TABLE IF NOT EXISTS immunization_series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_id UUID NOT NULL,
    vaccine_code TEXT NOT NULL,
    code TEXT NOT NULL,
    label TEXT NOT NULL,
    selector TEXT NOT NULL CHECK (selector IN ('default', 'product', 'age_at_first_dose')),
    min_age_value INT CHECK (min_age_value >= 0),
    min_age_unit TEXT REFERENCES immunization_units(unit),
    max_age_value INT CHECK (max_age_value > 0),
    max_age_unit TEXT REFERENCES immunization_units(unit),
    FOREIGN KEY (schedule_id, vaccine_code) REFERENCES immunization_vaccines(schedule_id, code) ON DELETE CASCADE,
    UNIQUE (schedule_id, vaccine_code, code),
    CHECK ((min_age_value IS NULL) = (min_age_unit IS NULL)),
    CHECK ((max_age_value IS NULL) = (max_age_unit IS NULL)),
    CHECK ((selector = 'age_at_first_dose') = (min_age_value IS NOT NULL)),
    CHECK (max_age_value IS NULL OR min_age_value IS NOT NULL)
);

CREATE TABLE IF NOT EXISTS immunization_doses (
    series_id UUID NOT NULL REFERENCES immunization_series(id) ON DELETE CASCADE,
    dose_number INT NOT NULL CHECK (dose_number >= 0),
    dose_label TEXT NOT NULL,
    timing TEXT CHECK (timing IN ('age', 'interval', 'repeat')),
    recommended_age_value INT CHECK (recommended_age_value >= 0),
    recommended_age_unit TEXT REFERENCES immunization_units(unit),
    after_dose_number INT CHECK (after_dose_number >= 0 AND after_dose_number < dose_number),
    min_interval_value INT CHECK (min_interval_value > 0),
    min_interval_unit TEXT REFERENCES immunization_units(unit),
    start_age_value INT CHECK (start_age_value >= 0),
    start_age_unit TEXT REFERENCES immunization_units(unit),
    every_value INT CHECK (every_value > 0),
    every_unit TEXT REFERENCES immunization_units(unit),
    late_after_value INT CHECK (late_after_value > 0),
    late_after_unit TEXT REFERENCES immunization_units(unit),
    max_age_value INT CHECK (max_age_value > 0),
    max_age_unit TEXT REFERENCES immunization_units(unit),
    notes TEXT,
    source_ref TEXT NOT NULL,
    sort_order INT NOT NULL,
    PRIMARY KEY (series_id, dose_number),
    FOREIGN KEY (series_id, after_dose_number) REFERENCES immunization_doses(series_id, dose_number),
    CHECK ((recommended_age_value IS NULL) = (recommended_age_unit IS NULL)),
    CHECK ((min_interval_value IS NULL) = (min_interval_unit IS NULL)),
    CHECK ((start_age_value IS NULL) = (start_age_unit IS NULL)),
    CHECK ((every_value IS NULL) = (every_unit IS NULL)),
    CHECK ((late_after_value IS NULL) = (late_after_unit IS NULL)),
    CHECK ((max_age_value IS NULL) = (max_age_unit IS NULL)),
    CHECK (CASE timing
        WHEN 'age' THEN recommended_age_value IS NOT NULL
            AND num_nonnulls(after_dose_number, min_interval_value, start_age_value, every_value) = 0
        WHEN 'interval' THEN after_dose_number IS NOT NULL AND min_interval_value IS NOT NULL
            AND num_nonnulls(recommended_age_value, start_age_value, every_value) = 0
        WHEN 'repeat' THEN every_value IS NOT NULL
            AND num_nonnulls(after_dose_number, start_age_value) = 1
            AND num_nonnulls(recommended_age_value, min_interval_value) = 0
        ELSE num_nonnulls(recommended_age_value, after_dose_number, min_interval_value, start_age_value, every_value) = 0
            AND late_after_value IS NULL AND max_age_value IS NULL
    END)
);

CREATE TABLE IF NOT EXISTS immunization_combinations (
    code TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    source_ref TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS immunization_combination_components (
    combination_code TEXT NOT NULL REFERENCES immunization_combinations(code) ON DELETE CASCADE,
    schedule_id UUID NOT NULL,
    vaccine_code TEXT NOT NULL,
    PRIMARY KEY (combination_code, schedule_id, vaccine_code),
    FOREIGN KEY (schedule_id, vaccine_code) REFERENCES immunization_vaccines(schedule_id, code) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS immunization_child_series (
    child_id UUID NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    vaccine_code TEXT NOT NULL,
    series_code TEXT NOT NULL,
    PRIMARY KEY (child_id, vaccine_code)
);

CREATE TABLE IF NOT EXISTS immunization_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    child_id UUID NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    vaccine_code TEXT NOT NULL,
    series_code TEXT NOT NULL,
    dose_number INT NOT NULL CHECK (dose_number >= 0),
    occurrence INT NOT NULL DEFAULT 1 CHECK (occurrence > 0),
    given_on DATE NOT NULL,
    place TEXT CHECK (place IN ('posyandu', 'puskesmas', 'klinik', 'rumah_sakit', 'lainnya')),
    note VARCHAR(200),
    combination_code TEXT REFERENCES immunization_combinations(code),
    created_by UUID NOT NULL REFERENCES users(id),
    updated_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (child_id, vaccine_code, dose_number, occurrence)
);

INSERT INTO immunization_schedules (code, name, source, source_url, published_year, is_active)
VALUES (
    'idai-2027',
    'Jadwal Imunisasi IDAI 2027',
    'IDAI 2027 + Kepmenkes 1098/2024, 345/2025',
    'https://www.idai.or.id/artikel/klinik/imunisasi/jadwal-imunisasi-anak-idai-2027',
    2027,
    TRUE
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO immunization_vaccines (schedule_id, code, name, is_program, is_regional, notes, alternative_group, sort_order)
SELECT s.id, v.code, v.name, v.is_program, v.is_regional, v.notes, v.alternative_group, v.sort_order
FROM immunization_schedules s
CROSS JOIN jsonb_to_recordset((
    '[{"code": "bcg", "name": "BCG", "notes": "Programme at 1 month ([KMK1098] p6).", "is_program": true, "sort_order": 4, "is_regional": false},' ||
    '{"code": "dengue", "name": "Dengue", "is_program": false, "sort_order": 15, "is_regional": false},' ||
    '{"code": "dtp", "name": "DPT / Td / Tdap", "notes": "Programme via DPT-HB-Hib or heksavalen at 2, 3 and 4 months, plus 18 months; DT at 7 years and Td at 8 and 11 years (school, [KMK1098] p7).", "is_program": true, "sort_order": 5, "is_regional": false},' ||
    '{"code": "hb", "name": "Hepatitis B", "notes": "HB-0 is in [KMK1098] p6. Doses 1–3 are given via DPT-HB-Hib, now heksavalen. The booster is given via DPT-HB-Hib at 18 months ([KMK1098] p7).", "is_program": true, "sort_order": 1, "is_regional": false},' ||
    '{"code": "hepa", "name": "Hepatitis A", "is_program": false, "sort_order": 13, "is_regional": false},' ||
    '{"code": "hib", "name": "Hib", "notes": "Programme via DPT-HB-Hib or heksavalen.", "is_program": true, "sort_order": 6, "is_regional": false},' ||
    '{"code": "hpv", "name": "HPV", "notes": "Programme for girls at 11 and 12 years (grade 5 and 6) ([KMK1098] p7). [IDAI-K] says \"BIAS … 1 dosis pada SD kelas 5\". BIAS: 1 dosis di SD kelas 5.", "is_program": true, "sort_order": 16, "is_regional": false},' ||
    '{"code": "influenza", "name": "Influenza", "is_program": false, "sort_order": 9, "is_regional": false},' ||
    '{"code": "ipv", "name": "Polio suntik (IPV)", "notes": "Programme at 4 and 9 months ([KMK1098] p6). Heksavalen (DPT-HB-Hib-IPV) replaces DPT-HB-Hib and IPV: some provinces from 2025, nationwide from 2026 ([KMK345] Diktum KESATU–KEDUA, [KMK932]). IDAI shows IPV only in its note: \"minimal 2x IPV … usia 4 dan 9 bulan\" [IDAI-K].", "is_program": true, "sort_order": 3, "is_regional": false},' ||
    '{"code": "je", "name": "Japanese encephalitis (JE)", "notes": "Untuk daerah endemis. Program: 10 bulan, \"hanya … daerah tertentu\" ([KMK1098] p6).", "is_program": true, "sort_order": 11, "is_regional": true},' ||
    '{"code": "mr-mmr", "name": "Campak-Rubela (MR) / MMR", "notes": "MR programme at 9 and 18 months, and at 7 years at school ([KMK1098] p6–7). MR and MMR fill the same doses, so they are one vaccine with a product note.", "is_program": true, "sort_order": 10, "is_regional": false, "alternative_group": "mr-mmr"},' ||
    '{"code": "pcv", "name": "Pneumokokus (PCV)", "notes": "Programme at 2, 3 and 12 months ([KMK1098] p6–7).", "is_program": true, "sort_order": 7, "is_regional": false},' ||
    '{"code": "polio-opv", "name": "Polio tetes (bOPV)", "notes": "Programme at 0–1, 2, 3 and 4 months ([KMK1098] p6).", "is_program": true, "sort_order": 2, "is_regional": false},' ||
    '{"code": "rotavirus", "name": "Rotavirus", "notes": "Programme at 2, 3 and 4 months ([KMK1098] p6).", "is_program": true, "sort_order": 8, "is_regional": false},' ||
    '{"code": "typhoid", "name": "Tifoid", "is_program": false, "sort_order": 14, "is_regional": false},' ||
    '{"code": "varicella", "name": "Varisela", "is_program": false, "sort_order": 12, "is_regional": false}]'
)::jsonb) AS v(
    code TEXT, name TEXT, is_program BOOLEAN, is_regional BOOLEAN, notes TEXT, alternative_group TEXT, sort_order INT
)
WHERE s.is_active
ON CONFLICT (schedule_id, code) DO NOTHING;

INSERT INTO immunization_series (
    schedule_id, vaccine_code, code, label, selector, min_age_value, min_age_unit, max_age_value, max_age_unit
)
SELECT s.id, v.vaccine_code, v.code, v.label, v.selector, v.min_age_value, v.min_age_unit, v.max_age_value, v.max_age_unit
FROM immunization_schedules s
CROSS JOIN jsonb_to_recordset((
    '[{"code": "default", "label": "BCG", "selector": "default", "vaccine_code": "bcg"},' ||
    '{"code": "default", "label": "Dengue", "selector": "default", "vaccine_code": "dengue"},' ||
    '{"code": "default", "label": "DPT / Td / Tdap", "selector": "default", "vaccine_code": "dtp"},' ||
    '{"code": "dtpa-2-4-6", "label": "Heksavalen DTPa 2, 4, 6 bulan", "selector": "product", "vaccine_code": "dtp"},' ||
    '{"code": "default", "label": "Hepatitis B", "selector": "default", "vaccine_code": "hb"},' ||
    '{"code": "dtpa-2-4-6", "label": "Heksavalen DTPa 2, 4, 6 bulan", "selector": "product", "vaccine_code": "hb"},' ||
    '{"code": "default", "label": "Hepatitis A", "selector": "default", "vaccine_code": "hepa"},' ||
    '{"code": "default", "label": "Hib", "selector": "default", "vaccine_code": "hib"},' ||
    '{"code": "dtpa-2-4-6", "label": "Heksavalen DTPa 2, 4, 6 bulan", "selector": "product", "vaccine_code": "hib"},' ||
    '{"code": "2-dose", "label": "2 dosis", "selector": "age_at_first_dose", "max_age_unit": "year", "min_age_unit": "year", "vaccine_code": "hpv", "max_age_value": 15, "min_age_value": 9},' ||
    '{"code": "3-dose-bivalent", "label": "3 dosis bivalen", "selector": "age_at_first_dose", "min_age_unit": "year", "vaccine_code": "hpv", "min_age_value": 15},' ||
    '{"code": "3-dose-quadri-nona", "label": "3 dosis kuadrivalen / nonavalen", "selector": "age_at_first_dose", "min_age_unit": "year", "vaccine_code": "hpv", "min_age_value": 15},' ||
    '{"code": "9-plus", "label": "Dosis pertama mulai 9 tahun", "selector": "age_at_first_dose", "min_age_unit": "year", "vaccine_code": "influenza", "min_age_value": 9},' ||
    '{"code": "default", "label": "Dosis pertama sebelum 9 tahun", "selector": "age_at_first_dose", "max_age_unit": "year", "min_age_unit": "month", "vaccine_code": "influenza", "max_age_value": 9, "min_age_value": 6},' ||
    '{"code": "default", "label": "Polio suntik (IPV)", "selector": "default", "vaccine_code": "ipv"},' ||
    '{"code": "dtpa-2-4-6", "label": "Heksavalen DTPa 2, 4, 6 bulan", "selector": "product", "vaccine_code": "ipv"},' ||
    '{"code": "default", "label": "Japanese encephalitis (JE)", "selector": "default", "vaccine_code": "je"},' ||
    '{"code": "default", "label": "MR / MMR", "selector": "default", "vaccine_code": "mr-mmr"},' ||
    '{"code": "idai-3p1", "label": "IDAI 3+1", "selector": "product", "vaccine_code": "pcv"},' ||
    '{"code": "program-2p1", "label": "Program 2+1", "selector": "product", "vaccine_code": "pcv"},' ||
    '{"code": "default", "label": "Polio tetes (bOPV)", "selector": "default", "vaccine_code": "polio-opv"},' ||
    '{"code": "program", "label": "Program", "selector": "product", "vaccine_code": "rotavirus"},' ||
    '{"code": "rv1", "label": "Monovalen", "selector": "product", "vaccine_code": "rotavirus"},' ||
    '{"code": "rv5", "label": "Pentavalen", "selector": "product", "vaccine_code": "rotavirus"},' ||
    '{"code": "polysaccharide", "label": "Polisakarida", "selector": "product", "vaccine_code": "typhoid"},' ||
    '{"code": "tcv", "label": "TCV", "selector": "product", "vaccine_code": "typhoid"},' ||
    '{"code": "bf", "label": "BF", "selector": "product", "vaccine_code": "varicella"},' ||
    '{"code": "msd", "label": "MSD", "selector": "product", "vaccine_code": "varicella"},' ||
    '{"code": "sinovax", "label": "Sinovax", "selector": "product", "vaccine_code": "varicella"}]'
)::jsonb) AS v(
    vaccine_code TEXT, code TEXT, label TEXT, selector TEXT,
    min_age_value INT, min_age_unit TEXT, max_age_value INT, max_age_unit TEXT
)
WHERE s.is_active
ON CONFLICT (schedule_id, vaccine_code, code) DO NOTHING;

INSERT INTO immunization_doses (
    series_id, dose_number, dose_label, timing, recommended_age_value, recommended_age_unit,
    after_dose_number, min_interval_value, min_interval_unit, start_age_value, start_age_unit,
    every_value, every_unit, late_after_value, late_after_unit, max_age_value, max_age_unit,
    notes, source_ref, sort_order
)
SELECT s.id, v.dose_number, v.dose_label, v.timing, v.recommended_age_value, v.recommended_age_unit,
       v.after_dose_number, v.min_interval_value, v.min_interval_unit, v.start_age_value, v.start_age_unit,
       v.every_value, v.every_unit, v.late_after_value, v.late_after_unit, v.max_age_value, v.max_age_unit,
       v.notes, v.source_ref, v.dose_number
FROM jsonb_to_recordset((
    '[{"notes": "Mulai usia 3 bulan, perlu uji tuberkulin terlebih dahulu.", "timing": "age", "dose_label": "BCG", "source_ref": "[IDAI-T] row BCG; [IDAI-K] BCG", "dose_number": 1, "series_code": "default", "max_age_unit": "month", "vaccine_code": "bcg", "max_age_value": 15, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "day", "recommended_age_value": 0},' ||
    '{"timing": "age", "dose_label": "DEN-1", "source_ref": "[IDAI-T]; [IDAI-K] DENGUE", "dose_number": 1, "series_code": "default", "vaccine_code": "dengue", "late_after_unit": "year", "late_after_value": 15, "recommended_age_unit": "year", "recommended_age_value": 4},' ||
    '{"timing": "interval", "dose_label": "DEN-2", "source_ref": "[IDAI-K] \"interval 3 bulan\"", "dose_number": 2, "series_code": "default", "vaccine_code": "dengue", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 3},' ||
    '{"notes": "Minimum age 6 weeks. [IDAI-K] also allows DTPa heksavalen at 2, 4 and 6 months.", "timing": "age", "dose_label": "DPT-1", "source_ref": "[IDAI-T]; [IDAI-K] DTP", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "DPT-2", "source_ref": "[IDAI-T]", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"timing": "age", "dose_label": "DPT-3", "source_ref": "[IDAI-T]", "dose_number": 3, "series_code": "default", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "DPT-4 (booster)", "source_ref": "[IDAI-T]; [KMK1098] p7", "dose_number": 4, "series_code": "default", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"timing": "age", "dose_label": "DPT-5 (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"5-7 tahun\"", "dose_number": 5, "series_code": "default", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 10, "late_after_unit": "year", "late_after_value": 3, "recommended_age_unit": "year", "recommended_age_value": 5},' ||
    '{"timing": "age", "dose_label": "Td/Tdap (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"10-18 tahun\"; [KMK1098] p7 (DT at 7 years, Td at 8 and 11 years)", "dose_number": 6, "series_code": "default", "vaccine_code": "dtp", "late_after_unit": "year", "late_after_value": 9, "recommended_age_unit": "year", "recommended_age_value": 10},' ||
    '{"notes": "Minimum age 6 weeks. [IDAI-K] also allows DTPa heksavalen at 2, 4 and 6 months.", "timing": "age", "dose_label": "DPT-1", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 1, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "DPT-2", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 2, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "DPT-3", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 3, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"timing": "age", "dose_label": "DPT-4 (booster)", "source_ref": "[IDAI-T]; [KMK1098] p7", "dose_number": 4, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 5, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"timing": "age", "dose_label": "DPT-5 (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"5-7 tahun\"", "dose_number": 5, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "dtp", "max_age_value": 10, "late_after_unit": "year", "late_after_value": 3, "recommended_age_unit": "year", "recommended_age_value": 5},' ||
    '{"timing": "age", "dose_label": "Td/Tdap (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"10-18 tahun\"; [KMK1098] p7 (DT at 7 years, Td at 8 and 11 years)", "dose_number": 6, "series_code": "dtpa-2-4-6", "vaccine_code": "dtp", "late_after_unit": "year", "late_after_value": 9, "recommended_age_unit": "year", "recommended_age_value": 10},' ||
    '{"notes": "[IDAI-K]: the birth dose should still be given after 7 days, though it works less well. Babies under 2000 g wait until 1 month old, unless the mother is HBsAg positive.", "timing": "age", "dose_label": "HB-0", "source_ref": "[IDAI-T] row Hepatitis B; [IDAI-K] HEPATITIS B; [KMK1098] p6", "dose_number": 0, "series_code": "default", "max_age_unit": "month", "vaccine_code": "hb", "max_age_value": 1, "late_after_unit": "day", "late_after_value": 1, "recommended_age_unit": "day", "recommended_age_value": 0},' ||
    '{"timing": "age", "dose_label": "HB-1", "source_ref": "[IDAI-T]", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "HB-2", "source_ref": "[IDAI-T]", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"timing": "age", "dose_label": "HB-3", "source_ref": "[IDAI-T]", "dose_number": 3, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "HB-4 (booster)", "source_ref": "[IDAI-T]; [KMK1098] p7", "dose_number": 4, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"notes": "[IDAI-K]: the birth dose should still be given after 7 days, though it works less well. Babies under 2000 g wait until 1 month old, unless the mother is HBsAg positive.", "timing": "age", "dose_label": "HB-0", "source_ref": "[IDAI-T] row Hepatitis B; [IDAI-K] HEPATITIS B; [KMK1098] p6", "dose_number": 0, "series_code": "dtpa-2-4-6", "max_age_unit": "month", "vaccine_code": "hb", "max_age_value": 1, "late_after_unit": "day", "late_after_value": 1, "recommended_age_unit": "day", "recommended_age_value": 0},' ||
    '{"timing": "age", "dose_label": "HB-1", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 1, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "HB-2", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 2, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "HB-3", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 3, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"timing": "age", "dose_label": "HB-4 (booster)", "source_ref": "[IDAI-T]; [KMK1098] p7", "dose_number": 4, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hb", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"notes": "Optimal from 12 months to 3 years (exclusive).", "timing": "age", "dose_label": "HepA-1", "source_ref": "[IDAI-T]; [IDAI-K] HEPATITIS A", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hepa", "max_age_value": 18, "late_after_unit": "day", "late_after_value": 735, "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"timing": "interval", "dose_label": "HepA-2", "source_ref": "[IDAI-K] \"interval min 6 bulan\"", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hepa", "max_age_value": 18, "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 6},' ||
    '{"timing": "age", "dose_label": "Hib-1", "source_ref": "[IDAI-T]; [IDAI-K] HIB", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "Hib-2", "source_ref": "[IDAI-T]", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"timing": "age", "dose_label": "Hib-3", "source_ref": "[IDAI-T]", "dose_number": 3, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "Hib-4 (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"booster usia 18 bulan\"", "dose_number": 4, "series_code": "default", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"timing": "age", "dose_label": "Hib-1", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 1, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "Hib-2", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 2, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "Hib-3", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 3, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"timing": "age", "dose_label": "Hib-4 (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"booster usia 18 bulan\"", "dose_number": 4, "series_code": "dtpa-2-4-6", "max_age_unit": "year", "vaccine_code": "hib", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"notes": "BIAS: 1 dosis di SD kelas 5.", "timing": "age", "dose_label": "HPV-1", "source_ref": "[IDAI-K] HPV; [IDAI-T]", "dose_number": 1, "series_code": "2-dose", "vaccine_code": "hpv", "recommended_age_unit": "year", "recommended_age_value": 9},' ||
    '{"timing": "interval", "dose_label": "HPV-2", "source_ref": "[IDAI-K] HPV; [IDAI-T]", "dose_number": 2, "series_code": "2-dose", "vaccine_code": "hpv", "late_after_unit": "month", "late_after_value": 6, "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 6},' ||
    '{"notes": "BIAS: 1 dosis di SD kelas 5.", "timing": "age", "dose_label": "HPV-1", "source_ref": "[IDAI-K]", "dose_number": 1, "series_code": "3-dose-bivalent", "vaccine_code": "hpv", "recommended_age_unit": "year", "recommended_age_value": 15},' ||
    '{"timing": "interval", "dose_label": "HPV-2", "source_ref": "[IDAI-K]", "dose_number": 2, "series_code": "3-dose-bivalent", "vaccine_code": "hpv", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 1},' ||
    '{"timing": "interval", "dose_label": "HPV-3", "source_ref": "[IDAI-K]", "dose_number": 3, "series_code": "3-dose-bivalent", "vaccine_code": "hpv", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 6},' ||
    '{"notes": "BIAS: 1 dosis di SD kelas 5.", "timing": "age", "dose_label": "HPV-1", "source_ref": "[IDAI-K]", "dose_number": 1, "series_code": "3-dose-quadri-nona", "vaccine_code": "hpv", "recommended_age_unit": "year", "recommended_age_value": 15},' ||
    '{"timing": "interval", "dose_label": "HPV-2", "source_ref": "[IDAI-K]", "dose_number": 2, "series_code": "3-dose-quadri-nona", "vaccine_code": "hpv", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 2},' ||
    '{"timing": "interval", "dose_label": "HPV-3", "source_ref": "[IDAI-K]", "dose_number": 3, "series_code": "3-dose-quadri-nona", "vaccine_code": "hpv", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 6},' ||
    '{"notes": "When the first dose is given at 9 years or older, the initial course is one dose.", "timing": "age", "dose_label": "Flu-1", "source_ref": "[IDAI-K] INFLUENZA; catalog owner decision A5", "dose_number": 1, "series_code": "9-plus", "vaccine_code": "influenza", "recommended_age_unit": "year", "recommended_age_value": 9},' ||
    '{"notes": "Repeat every 1 year after the last dose.", "timing": "repeat", "dose_label": "Yearly", "every_unit": "year", "source_ref": "[IDAI-K] \"pengulangan setiap tahun satu kali\"; [IDAI-T]", "dose_number": 3, "every_value": 1, "series_code": "9-plus", "vaccine_code": "influenza", "after_dose_number": 1},' ||
    '{"timing": "age", "dose_label": "Flu-1", "source_ref": "[IDAI-K] INFLUENZA \"mulai usia 6 bulan\"", "dose_number": 1, "series_code": "default", "vaccine_code": "influenza", "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"notes": "Only when Flu-1 was given before 9 years.", "timing": "interval", "dose_label": "Flu-2", "source_ref": "[IDAI-K] \"6 bulan-8 tahun, berikan 2 dosis … interval 4 minggu\"", "dose_number": 2, "series_code": "default", "vaccine_code": "influenza", "after_dose_number": 1, "min_interval_unit": "week", "min_interval_value": 4},' ||
    '{"notes": "Repeat every 1 year after the last dose.", "timing": "repeat", "dose_label": "Yearly", "every_unit": "year", "source_ref": "[IDAI-K] \"pengulangan setiap tahun satu kali\"; [IDAI-T]", "dose_number": 3, "every_value": 1, "series_code": "default", "vaccine_code": "influenza", "after_dose_number": 2},' ||
    '{"timing": "age", "dose_label": "IPV-1", "source_ref": "[IDAI-K] POLIO \"usia 4 dan 9 bulan\"; [KMK1098] p6", "dose_number": 1, "series_code": "default", "vaccine_code": "ipv", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "IPV-2", "source_ref": "[IDAI-K] POLIO \"usia 4 dan 9 bulan\"; [KMK1098] p6", "dose_number": 2, "series_code": "default", "vaccine_code": "ipv", "late_after_unit": "month", "late_after_value": 3, "recommended_age_unit": "month", "recommended_age_value": 9},' ||
    '{"timing": "age", "dose_label": "IPV-1", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 1, "series_code": "dtpa-2-4-6", "vaccine_code": "ipv", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "IPV-2", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 2, "series_code": "dtpa-2-4-6", "vaccine_code": "ipv", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "IPV-3", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 3, "series_code": "dtpa-2-4-6", "vaccine_code": "ipv", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"timing": "age", "dose_label": "IPV-4 (booster)", "source_ref": "[IDAI-K] DTP; catalog owner decision A4", "dose_number": 4, "series_code": "dtpa-2-4-6", "vaccine_code": "ipv", "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"notes": "Untuk daerah endemis. Program: 10 bulan ([KMK1098] p6).", "timing": "age", "dose_label": "JE-1", "source_ref": "[IDAI-T] (red); [IDAI-K] JE", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "je", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 3, "recommended_age_unit": "month", "recommended_age_value": 9},' ||
    '{"notes": "The chart shows 24 months.", "timing": "interval", "dose_label": "JE-2 (booster)", "source_ref": "[IDAI-T]; [IDAI-K] \"Booster … 1-2 tahun kemudian\"", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "je", "max_age_value": 18, "late_after_unit": "year", "late_after_value": 1, "after_dose_number": 1, "min_interval_unit": "year", "min_interval_value": 1},' ||
    '{"notes": "Record whether the dose was MR or MMR. [IDAI-K]: when a child reaches 12 months without MR, give MR/MMR with the second dose 6 months later.", "timing": "age", "dose_label": "MR-1", "source_ref": "[IDAI-T]; [IDAI-K] MR/MMR; [KMK1098] p6", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "mr-mmr", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 3, "recommended_age_unit": "month", "recommended_age_value": 9},' ||
    '{"timing": "age", "dose_label": "MR-2 (booster)", "source_ref": "[IDAI-T]; [KMK1098] p7 (18 months)", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "mr-mmr", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 9, "recommended_age_unit": "month", "recommended_age_value": 15},' ||
    '{"timing": "age", "dose_label": "MR-3 (booster)", "source_ref": "[IDAI-T]; [IDAI-K]; [KMK1098] p7 (7 years, school)", "dose_number": 3, "series_code": "default", "max_age_unit": "year", "vaccine_code": "mr-mmr", "max_age_value": 18, "late_after_unit": "year", "late_after_value": 3, "recommended_age_unit": "year", "recommended_age_value": 5},' ||
    '{"notes": "[IDAI-K] late start: start at 7–12 months → 2 doses plus a booster; at 1–2 years → 2 doses; at 2–5 years → PCV10 2 doses, or PCV13/15/20 1 dose. Children over 5 at high risk (the orange cells) get 1 dose.", "timing": "age", "dose_label": "PCV-1", "source_ref": "[IDAI-T]; [IDAI-K] PCV \"usia 2, 4 dan 6 bulan\"", "dose_number": 1, "series_code": "idai-3p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "PCV-2", "source_ref": "[IDAI-T]; [IDAI-K] PCV \"usia 2, 4 dan 6 bulan\"", "dose_number": 2, "series_code": "idai-3p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "PCV-3", "source_ref": "[IDAI-T]; [IDAI-K] PCV \"usia 2, 4 dan 6 bulan\"", "dose_number": 3, "series_code": "idai-3p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 3, "recommended_age_unit": "month", "recommended_age_value": 6},' ||
    '{"notes": "IDAI: \"12-15 bulan\".", "timing": "age", "dose_label": "PCV-4 (booster)", "source_ref": "[IDAI-T]; [IDAI-K]", "dose_number": 4, "series_code": "idai-3p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"notes": "[IDAI-K] late start: start at 7–12 months → 2 doses plus a booster; at 1–2 years → 2 doses; at 2–5 years → PCV10 2 doses, or PCV13/15/20 1 dose. Children over 5 at high risk (the orange cells) get 1 dose.", "timing": "age", "dose_label": "PCV-1", "source_ref": "[KMK1098] p6; [IDAI-K] \"PCV13 … usia 2, 3 dan 12 bulan\"", "dose_number": 1, "series_code": "program-2p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "PCV-2", "source_ref": "[KMK1098] p6; [IDAI-K] \"PCV13 … usia 2, 3 dan 12 bulan\"", "dose_number": 2, "series_code": "program-2p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"timing": "age", "dose_label": "PCV-3 (booster)", "source_ref": "[KMK1098] p7", "dose_number": 3, "series_code": "program-2p1", "max_age_unit": "year", "vaccine_code": "pcv", "max_age_value": 6, "late_after_unit": "month", "late_after_value": 3, "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"notes": "At birth (discharge).", "timing": "age", "dose_label": "OPV-0", "source_ref": "[IDAI-T]; [IDAI-K] POLIO; [KMK1098]", "dose_number": 0, "series_code": "default", "max_age_unit": "month", "vaccine_code": "polio-opv", "max_age_value": 2, "late_after_unit": "month", "late_after_value": 2, "recommended_age_unit": "day", "recommended_age_value": 0},' ||
    '{"timing": "age", "dose_label": "OPV-1", "source_ref": "[IDAI-T]", "dose_number": 1, "series_code": "default", "max_age_unit": "year", "vaccine_code": "polio-opv", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "OPV-2", "source_ref": "[IDAI-T]", "dose_number": 2, "series_code": "default", "max_age_unit": "year", "vaccine_code": "polio-opv", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"timing": "age", "dose_label": "OPV-3", "source_ref": "[IDAI-T]", "dose_number": 3, "series_code": "default", "max_age_unit": "year", "vaccine_code": "polio-opv", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "OPV-4 (booster)", "source_ref": "[IDAI-T]", "dose_number": 4, "series_code": "default", "max_age_unit": "year", "vaccine_code": "polio-opv", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 6, "recommended_age_unit": "month", "recommended_age_value": 18},' ||
    '{"timing": "age", "dose_label": "RV-1", "source_ref": "[KMK1098] p6; [IDAI-K] \"Program … 2, 3, dan 4 bulan\"", "dose_number": 1, "series_code": "program", "vaccine_code": "rotavirus", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "RV-2", "source_ref": "[KMK1098] p6; [IDAI-K] \"Program … 2, 3, dan 4 bulan\"", "dose_number": 2, "series_code": "program", "vaccine_code": "rotavirus", "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 3},' ||
    '{"notes": "IDAI: \"paling lambat usia 6 bulan 29 hari\".", "timing": "age", "dose_label": "RV-3", "source_ref": "[IDAI-K]", "dose_number": 3, "series_code": "program", "max_age_unit": "month", "vaccine_code": "rotavirus", "max_age_value": 7, "late_after_unit": "month", "late_after_value": 1, "recommended_age_unit": "month", "recommended_age_value": 4},' ||
    '{"timing": "age", "dose_label": "RV-1", "source_ref": "[IDAI-K] ROTAVIRUS", "dose_number": 1, "series_code": "rv1", "max_age_unit": "week", "vaccine_code": "rotavirus", "max_age_value": 13, "late_after_unit": "week", "late_after_value": 7, "recommended_age_unit": "week", "recommended_age_value": 6},' ||
    '{"timing": "interval", "dose_label": "RV-2", "source_ref": "[IDAI-K] ROTAVIRUS", "dose_number": 2, "series_code": "rv1", "max_age_unit": "week", "vaccine_code": "rotavirus", "max_age_value": 24, "after_dose_number": 1, "min_interval_unit": "week", "min_interval_value": 4},' ||
    '{"timing": "age", "dose_label": "RV-1", "source_ref": "[IDAI-K]", "dose_number": 1, "series_code": "rv5", "max_age_unit": "week", "vaccine_code": "rotavirus", "max_age_value": 13, "late_after_unit": "week", "late_after_value": 7, "recommended_age_unit": "week", "recommended_age_value": 6},' ||
    '{"timing": "interval", "dose_label": "RV-2", "source_ref": "[IDAI-K]", "dose_number": 2, "series_code": "rv5", "vaccine_code": "rotavirus", "late_after_unit": "week", "late_after_value": 6, "after_dose_number": 1, "min_interval_unit": "week", "min_interval_value": 4},' ||
    '{"timing": "interval", "dose_label": "RV-3", "source_ref": "[IDAI-K]", "dose_number": 3, "series_code": "rv5", "max_age_unit": "week", "vaccine_code": "rotavirus", "max_age_value": 32, "late_after_unit": "week", "late_after_value": 6, "after_dose_number": 2, "min_interval_unit": "week", "min_interval_value": 4},' ||
    '{"timing": "age", "dose_label": "Ty-1", "source_ref": "[IDAI-T]; [IDAI-K] TIFOID \"diulang tiap 3 tahun\"", "dose_number": 1, "series_code": "polysaccharide", "max_age_unit": "year", "vaccine_code": "typhoid", "max_age_value": 5, "late_after_unit": "year", "late_after_value": 1, "recommended_age_unit": "year", "recommended_age_value": 2},' ||
    '{"timing": "repeat", "dose_label": "Ty (repeat)", "every_unit": "year", "source_ref": "[IDAI-T]; [IDAI-K] TIFOID \"diulang tiap 3 tahun\"", "dose_number": 2, "every_value": 3, "series_code": "polysaccharide", "vaccine_code": "typhoid", "after_dose_number": 1},' ||
    '{"notes": "No routine repeat. When given before 2 years, repeat at 5 years.", "timing": "age", "dose_label": "Ty-1", "source_ref": "[IDAI-K]", "dose_number": 1, "series_code": "tcv", "vaccine_code": "typhoid", "recommended_age_unit": "year", "recommended_age_value": 2},' ||
    '{"timing": "age", "dose_label": "V-1", "source_ref": "[IDAI-K] \"Vaksin varisela BF untuk 1-12 th: 1 dosis\"", "dose_number": 1, "series_code": "bf", "max_age_unit": "year", "vaccine_code": "varicella", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 12, "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"timing": "age", "dose_label": "V-1", "source_ref": "[IDAI-K] VARISELA; [IDAI-T]", "dose_number": 1, "series_code": "msd", "max_age_unit": "year", "vaccine_code": "varicella", "max_age_value": 18, "late_after_unit": "month", "late_after_value": 12, "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"notes": "3 months after V-1 at 1–12 years, or 4–8 weeks after at 13 years and over.", "timing": "interval", "dose_label": "V-2", "source_ref": "[IDAI-K] VARISELA; [IDAI-T]", "dose_number": 2, "series_code": "msd", "vaccine_code": "varicella", "after_dose_number": 1, "min_interval_unit": "month", "min_interval_value": 3},' ||
    '{"timing": "age", "dose_label": "V-1", "source_ref": "[IDAI-K]", "dose_number": 1, "series_code": "sinovax", "vaccine_code": "varicella", "recommended_age_unit": "month", "recommended_age_value": 12},' ||
    '{"notes": "Optional (\"1–2 dosis\"; no interval stated).", "dose_label": "V-2", "source_ref": "[IDAI-K]", "dose_number": 2, "series_code": "sinovax", "vaccine_code": "varicella"}]'
)::jsonb) AS v(
    vaccine_code TEXT, series_code TEXT, dose_number INT, dose_label TEXT, timing TEXT,
    recommended_age_value INT, recommended_age_unit TEXT, after_dose_number INT,
    min_interval_value INT, min_interval_unit TEXT, start_age_value INT, start_age_unit TEXT,
    every_value INT, every_unit TEXT, late_after_value INT, late_after_unit TEXT,
    max_age_value INT, max_age_unit TEXT, notes TEXT, source_ref TEXT
)
JOIN immunization_series s ON s.vaccine_code = v.vaccine_code AND s.code = v.series_code
JOIN immunization_schedules schedule ON schedule.id = s.schedule_id AND schedule.is_active
ON CONFLICT (series_id, dose_number) DO NOTHING;

INSERT INTO immunization_combinations (code, label, source_ref)
SELECT v.code, v.label, v.source_ref
FROM jsonb_to_recordset((
    '[{"code": "heksavalen", "label": "Heksavalen (DPT-HB-Hib-IPV)", "source_ref": "[KMK345] Diktum KESATU–KEDUA; [KMK932]; [IDAI-K] DTP and POLIO"},' ||
    '{"code": "mmrv", "label": "MMRV", "source_ref": "[IDAI-K] VARISELA"},' ||
    '{"code": "pentavalen", "label": "Pentavalen (DPT-HB-Hib)", "source_ref": "[KMK1098] p6–7"}]'
)::jsonb) AS v(code TEXT, label TEXT, source_ref TEXT)
ON CONFLICT (code) DO NOTHING;

INSERT INTO immunization_combination_components (combination_code, schedule_id, vaccine_code)
SELECT v.combination_code, s.id, v.vaccine_code
FROM immunization_schedules s
CROSS JOIN jsonb_to_recordset((
    '[{"vaccine_code": "dtp", "combination_code": "heksavalen"},' ||
    '{"vaccine_code": "hb", "combination_code": "heksavalen"},' ||
    '{"vaccine_code": "hib", "combination_code": "heksavalen"},' ||
    '{"vaccine_code": "ipv", "combination_code": "heksavalen"},' ||
    '{"vaccine_code": "mr-mmr", "combination_code": "mmrv"},' ||
    '{"vaccine_code": "varicella", "combination_code": "mmrv"},' ||
    '{"vaccine_code": "dtp", "combination_code": "pentavalen"},' ||
    '{"vaccine_code": "hb", "combination_code": "pentavalen"},' ||
    '{"vaccine_code": "hib", "combination_code": "pentavalen"}]'
)::jsonb) AS v(combination_code TEXT, vaccine_code TEXT)
WHERE s.is_active
ON CONFLICT (combination_code, schedule_id, vaccine_code) DO NOTHING;

INSERT INTO permissions (id, name, display_name, resource, action)
VALUES (gen_random_uuid(), 'list_any_immunization', 'List Any Immunization', 'immunization', 'list_any')
ON CONFLICT (name) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.name = 'list_any_immunization' AND p.resource = 'immunization'
    AND p.action = 'list_any' AND p.deleted_at IS NULL
WHERE r.name IN ('admin', 'superadmin') AND r.deleted_at IS NULL
ON CONFLICT DO NOTHING;
