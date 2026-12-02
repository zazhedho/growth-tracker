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
    min_age_unit TEXT CHECK (min_age_unit IN ('day', 'week', 'month', 'year')),
    max_age_value INT CHECK (max_age_value > 0),
    max_age_unit TEXT CHECK (max_age_unit IN ('day', 'week', 'month', 'year')),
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
    recommended_age_unit TEXT CHECK (recommended_age_unit IN ('day', 'week', 'month', 'year')),
    after_dose_number INT CHECK (after_dose_number >= 0 AND after_dose_number < dose_number),
    min_interval_value INT CHECK (min_interval_value > 0),
    min_interval_unit TEXT CHECK (min_interval_unit IN ('day', 'week', 'month', 'year')),
    start_age_value INT CHECK (start_age_value >= 0),
    start_age_unit TEXT CHECK (start_age_unit IN ('day', 'week', 'month', 'year')),
    every_value INT CHECK (every_value > 0),
    every_unit TEXT CHECK (every_unit IN ('day', 'week', 'month', 'year')),
    late_after_value INT CHECK (late_after_value > 0),
    late_after_unit TEXT CHECK (late_after_unit IN ('day', 'week', 'month', 'year')),
    max_age_value INT CHECK (max_age_value > 0),
    max_age_unit TEXT CHECK (max_age_unit IN ('day', 'week', 'month', 'year')),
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
CROSS JOIN (VALUES
    ('hb', 'Hepatitis B', TRUE, FALSE, 'HB-0 is in [KMK1098] p6. Doses 1–3 are given via DPT-HB-Hib, now heksavalen. The booster is given via DPT-HB-Hib at 18 months ([KMK1098] p7).', NULL, 1),
    ('polio-opv', 'Polio tetes (bOPV)', TRUE, FALSE, 'Programme at 0–1, 2, 3 and 4 months ([KMK1098] p6).', NULL, 2),
    ('ipv', 'Polio suntik (IPV)', TRUE, FALSE, 'Programme at 4 and 9 months ([KMK1098] p6). It is inside heksavalen from 2025 [KMK345]. IDAI shows IPV only in its note: "minimal 2x IPV … usia 4 dan 9 bulan" [IDAI-K].', NULL, 3),
    ('bcg', 'BCG', TRUE, FALSE, 'Programme at 1 month ([KMK1098] p6).', NULL, 4),
    ('dtp', 'DTP / Td / Tdap', TRUE, FALSE, 'Programme via DPT-HB-Hib or heksavalen at 2, 3 and 4 months, plus 18 months; DT at 7 years and Td at 8 and 11 years (school, [KMK1098] p7).', NULL, 5),
    ('hib', 'Hib', TRUE, FALSE, 'Programme via DPT-HB-Hib or heksavalen.', NULL, 6),
    ('pcv', 'Pneumokokus (PCV)', TRUE, FALSE, 'Programme at 2, 3 and 12 months ([KMK1098] p6–7).', NULL, 7),
    ('rotavirus', 'Rotavirus', TRUE, FALSE, 'Programme at 2, 3 and 4 months ([KMK1098] p6).', NULL, 8),
    ('influenza', 'Influenza', FALSE, FALSE, NULL, NULL, 9),
    ('mr-mmr', 'Campak-Rubela (MR) / MMR', TRUE, FALSE, 'MR programme at 9 and 18 months, and at 7 years at school ([KMK1098] p6–7). MR and MMR fill the same doses, so they are one vaccine with a product note.', 'mr-mmr', 10),
    ('je', 'Japanese encephalitis (JE)', TRUE, TRUE, 'Untuk daerah endemis. Program: 10 bulan, "hanya … daerah tertentu" ([KMK1098] p6).', NULL, 11),
    ('varicella', 'Varisela', FALSE, FALSE, NULL, NULL, 12),
    ('hepa', 'Hepatitis A', FALSE, FALSE, NULL, NULL, 13),
    ('typhoid', 'Tifoid', FALSE, FALSE, NULL, NULL, 14),
    ('dengue', 'Dengue', FALSE, FALSE, NULL, NULL, 15),
    ('hpv', 'HPV', TRUE, FALSE, 'Programme for girls at 11 and 12 years (grade 5 and 6) ([KMK1098] p7). [IDAI-K] says "BIAS … 1 dosis pada SD kelas 5". BIAS: 1 dosis di SD kelas 5.', NULL, 16)
) AS v(code, name, is_program, is_regional, notes, alternative_group, sort_order)
WHERE s.code = 'idai-2027'
ON CONFLICT (schedule_id, code) DO NOTHING;

INSERT INTO immunization_series (
    schedule_id, vaccine_code, code, label, selector, min_age_value, min_age_unit, max_age_value, max_age_unit
)
SELECT s.id, v.vaccine_code, v.code, v.label, v.selector, v.min_age_value, v.min_age_unit, v.max_age_value, v.max_age_unit
FROM immunization_schedules s
CROSS JOIN (VALUES
    ('hb', 'default', 'Hepatitis B', 'default', NULL, NULL, NULL, NULL),
    ('hb', 'dtpa-2-4-6', 'Heksavalen DTPa 2, 4, 6 bulan', 'product', NULL, NULL, NULL, NULL),
    ('polio-opv', 'default', 'Polio tetes (bOPV)', 'default', NULL, NULL, NULL, NULL),
    ('ipv', 'default', 'Polio suntik (IPV)', 'default', NULL, NULL, NULL, NULL),
    ('ipv', 'dtpa-2-4-6', 'Heksavalen DTPa 2, 4, 6 bulan', 'product', NULL, NULL, NULL, NULL),
    ('bcg', 'default', 'BCG', 'default', NULL, NULL, NULL, NULL),
    ('dtp', 'default', 'DTP / Td / Tdap', 'default', NULL, NULL, NULL, NULL),
    ('dtp', 'dtpa-2-4-6', 'Heksavalen DTPa 2, 4, 6 bulan', 'product', NULL, NULL, NULL, NULL),
    ('hib', 'default', 'Hib', 'default', NULL, NULL, NULL, NULL),
    ('hib', 'dtpa-2-4-6', 'Heksavalen DTPa 2, 4, 6 bulan', 'product', NULL, NULL, NULL, NULL),
    ('pcv', 'idai-3p1', 'IDAI 3+1', 'product', NULL, NULL, NULL, NULL),
    ('pcv', 'program-2p1', 'Program 2+1', 'product', NULL, NULL, NULL, NULL),
    ('rotavirus', 'rv1', 'Monovalen', 'product', NULL, NULL, NULL, NULL),
    ('rotavirus', 'rv5', 'Pentavalen', 'product', NULL, NULL, NULL, NULL),
    ('rotavirus', 'program', 'Program', 'product', NULL, NULL, NULL, NULL),
    ('influenza', 'default', 'Dosis pertama sebelum 9 tahun', 'age_at_first_dose', 6, 'month', 9, 'year'),
    ('influenza', '9-plus', 'Dosis pertama mulai 9 tahun', 'age_at_first_dose', 9, 'year', NULL, NULL),
    ('mr-mmr', 'default', 'MR / MMR', 'default', NULL, NULL, NULL, NULL),
    ('je', 'default', 'Japanese encephalitis (JE)', 'default', NULL, NULL, NULL, NULL),
    ('varicella', 'msd', 'MSD', 'product', NULL, NULL, NULL, NULL),
    ('varicella', 'bf', 'BF', 'product', NULL, NULL, NULL, NULL),
    ('varicella', 'sinovax', 'Sinovax', 'product', NULL, NULL, NULL, NULL),
    ('hepa', 'default', 'Hepatitis A', 'default', NULL, NULL, NULL, NULL),
    ('typhoid', 'polysaccharide', 'Polisakarida', 'product', NULL, NULL, NULL, NULL),
    ('typhoid', 'tcv', 'TCV', 'product', NULL, NULL, NULL, NULL),
    ('dengue', 'default', 'Dengue', 'default', NULL, NULL, NULL, NULL),
    ('hpv', '2-dose', '2 dosis', 'age_at_first_dose', 9, 'year', 15, 'year'),
    ('hpv', '3-dose-bivalent', '3 dosis bivalen', 'age_at_first_dose', 15, 'year', NULL, NULL),
    ('hpv', '3-dose-quadri-nona', '3 dosis kuadrivalen / nonavalen', 'age_at_first_dose', 15, 'year', NULL, NULL)
) AS v(vaccine_code, code, label, selector, min_age_value, min_age_unit, max_age_value, max_age_unit)
WHERE s.code = 'idai-2027'
ON CONFLICT (schedule_id, vaccine_code, code) DO NOTHING;

INSERT INTO immunization_doses (
    series_id, dose_number, dose_label, timing, recommended_age_value, recommended_age_unit,
    after_dose_number, min_interval_value, min_interval_unit, start_age_value, start_age_unit,
    every_value, every_unit, late_after_value, late_after_unit, max_age_value, max_age_unit,
    notes, source_ref, sort_order
)
SELECT s.id, v.number, v.label, v.timing, v.age_value, v.age_unit,
       v.after_number, v.interval_value, v.interval_unit, v.start_value, v.start_unit,
       v.every_value, v.every_unit, v.late_value, v.late_unit, v.max_value, v.max_unit,
       v.notes, v.source_ref, v.number
FROM (VALUES
    ('hb', 'default', 0, 'HB-0', 'age', 0, 'day', NULL, NULL, NULL, NULL::INT, NULL, NULL, NULL, 1, 'day', 1, 'month', '[IDAI-K]: the birth dose should still be given after 7 days, though it works less well. Babies under 2000 g wait until 1 month old, unless the mother is HBsAg positive.', '[IDAI-T] row Hepatitis B; [IDAI-K] HEPATITIS B; [KMK1098] p6'),
    ('hb', 'default', 1, 'HB-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('hb', 'default', 2, 'HB-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('hb', 'default', 3, 'HB-3', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('hb', 'default', 4, 'HB-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 18, 'year', NULL, '[IDAI-T]; [KMK1098] p7'),
    ('hb', 'dtpa-2-4-6', 0, 'HB-0', 'age', 0, 'day', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'day', 1, 'month', '[IDAI-K]: the birth dose should still be given after 7 days, though it works less well. Babies under 2000 g wait until 1 month old, unless the mother is HBsAg positive.', '[IDAI-T] row Hepatitis B; [IDAI-K] HEPATITIS B; [KMK1098] p6'),
    ('hb', 'dtpa-2-4-6', 1, 'HB-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hb', 'dtpa-2-4-6', 2, 'HB-2', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hb', 'dtpa-2-4-6', 3, 'HB-3', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hb', 'dtpa-2-4-6', 4, 'HB-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 18, 'year', NULL, '[IDAI-T]; [KMK1098] p7'),
    ('polio-opv', 'default', 0, 'OPV-0', 'age', 0, 'day', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 2, 'month', 2, 'month', 'At birth (discharge).', '[IDAI-T]; [IDAI-K] POLIO; [KMK1098]'),
    ('polio-opv', 'default', 1, 'OPV-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('polio-opv', 'default', 2, 'OPV-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('polio-opv', 'default', 3, 'OPV-3', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('polio-opv', 'default', 4, 'OPV-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 18, 'year', NULL, '[IDAI-T]'),
    ('ipv', 'default', 1, 'IPV-1', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[IDAI-K] POLIO "usia 4 dan 9 bulan"; [KMK1098] p6'),
    ('ipv', 'default', 2, 'IPV-2', 'age', 9, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'month', NULL, NULL, NULL, '[IDAI-K] POLIO "usia 4 dan 9 bulan"; [KMK1098] p6'),
    ('ipv', 'dtpa-2-4-6', 1, 'IPV-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('ipv', 'dtpa-2-4-6', 2, 'IPV-2', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('ipv', 'dtpa-2-4-6', 3, 'IPV-3', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('ipv', 'dtpa-2-4-6', 4, 'IPV-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('bcg', 'default', 1, 'BCG', 'age', 0, 'day', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 15, 'month', 'Mulai usia 3 bulan, perlu uji tuberkulin terlebih dahulu.', '[IDAI-T] row BCG; [IDAI-K] BCG'),
    ('dtp', 'default', 1, 'DTP-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', 'Minimum age 6 weeks. [IDAI-K] also allows DTPa heksavalen at 2, 4 and 6 months.', '[IDAI-T]; [IDAI-K] DTP'),
    ('dtp', 'default', 2, 'DTP-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', NULL, '[IDAI-T]'),
    ('dtp', 'default', 3, 'DTP-3', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', NULL, '[IDAI-T]'),
    ('dtp', 'default', 4, 'DTP-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 5, 'year', NULL, '[IDAI-T]; [KMK1098] p7'),
    ('dtp', 'default', 5, 'DTP-5 (booster)', 'age', 5, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'year', 10, 'year', NULL, '[IDAI-T]; [IDAI-K] "5-7 tahun"'),
    ('dtp', 'default', 6, 'Td/Tdap (booster)', 'age', 10, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 9, 'year', NULL, NULL, NULL, '[IDAI-T]; [IDAI-K] "10-18 tahun"; [KMK1098] p7 (DT at 7 years, Td at 8 and 11 years)'),
    ('dtp', 'dtpa-2-4-6', 1, 'DTP-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', 'Minimum age 6 weeks. [IDAI-K] also allows DTPa heksavalen at 2, 4 and 6 months.', '[IDAI-K] DTP; catalog owner decision A4'),
    ('dtp', 'dtpa-2-4-6', 2, 'DTP-2', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('dtp', 'dtpa-2-4-6', 3, 'DTP-3', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 5, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('dtp', 'dtpa-2-4-6', 4, 'DTP-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 5, 'year', NULL, '[IDAI-T]; [KMK1098] p7'),
    ('dtp', 'dtpa-2-4-6', 5, 'DTP-5 (booster)', 'age', 5, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'year', 10, 'year', NULL, '[IDAI-T]; [IDAI-K] "5-7 tahun"'),
    ('dtp', 'dtpa-2-4-6', 6, 'Td/Tdap (booster)', 'age', 10, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 9, 'year', NULL, NULL, NULL, '[IDAI-T]; [IDAI-K] "10-18 tahun"; [KMK1098] p7 (DT at 7 years, Td at 8 and 11 years)'),
    ('hib', 'default', 1, 'Hib-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-T]; [IDAI-K] HIB'),
    ('hib', 'default', 2, 'Hib-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-T]'),
    ('hib', 'default', 3, 'Hib-3', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-T]'),
    ('hib', 'default', 4, 'Hib-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 6, 'year', NULL, '[IDAI-T]; [IDAI-K] "booster usia 18 bulan"'),
    ('hib', 'dtpa-2-4-6', 1, 'Hib-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hib', 'dtpa-2-4-6', 2, 'Hib-2', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hib', 'dtpa-2-4-6', 3, 'Hib-3', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-K] DTP; catalog owner decision A4'),
    ('hib', 'dtpa-2-4-6', 4, 'Hib-4 (booster)', 'age', 18, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 6, 'year', NULL, '[IDAI-T]; [IDAI-K] "booster usia 18 bulan"'),
    ('pcv', 'idai-3p1', 1, 'PCV-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', '[IDAI-K] late start: start at 7–12 months → 2 doses plus a booster; at 1–2 years → 2 doses; at 2–5 years → PCV10 2 doses, or PCV13/15/20 1 dose. Children over 5 at high risk (the orange cells) get 1 dose.', '[IDAI-T]; [IDAI-K] PCV "usia 2, 4 dan 6 bulan"'),
    ('pcv', 'idai-3p1', 2, 'PCV-2', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[IDAI-T]; [IDAI-K] PCV "usia 2, 4 dan 6 bulan"'),
    ('pcv', 'idai-3p1', 3, 'PCV-3', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'month', 6, 'year', NULL, '[IDAI-T]; [IDAI-K] PCV "usia 2, 4 dan 6 bulan"'),
    ('pcv', 'idai-3p1', 4, 'PCV-4 (booster)', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 6, 'month', 6, 'year', 'IDAI: "12-15 bulan".', '[IDAI-T]; [IDAI-K]'),
    ('pcv', 'program-2p1', 1, 'PCV-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', '[IDAI-K] late start: start at 7–12 months → 2 doses plus a booster; at 1–2 years → 2 doses; at 2–5 years → PCV10 2 doses, or PCV13/15/20 1 dose. Children over 5 at high risk (the orange cells) get 1 dose.', '[KMK1098] p6; [IDAI-K] "PCV13 … usia 2, 3 dan 12 bulan"'),
    ('pcv', 'program-2p1', 2, 'PCV-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 6, 'year', NULL, '[KMK1098] p6; [IDAI-K] "PCV13 … usia 2, 3 dan 12 bulan"'),
    ('pcv', 'program-2p1', 3, 'PCV-3 (booster)', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'month', 6, 'year', NULL, '[KMK1098] p7'),
    ('rotavirus', 'rv1', 1, 'RV-1', 'age', 6, 'week', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 7, 'week', 13, 'week', NULL, '[IDAI-K] ROTAVIRUS'),
    ('rotavirus', 'rv1', 2, 'RV-2', 'interval', NULL, NULL, 1, 4, 'week', NULL, NULL, NULL, NULL, NULL, NULL, 24, 'week', NULL, '[IDAI-K] ROTAVIRUS'),
    ('rotavirus', 'rv5', 1, 'RV-1', 'age', 6, 'week', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 7, 'week', 13, 'week', NULL, '[IDAI-K]'),
    ('rotavirus', 'rv5', 2, 'RV-2', 'interval', NULL, NULL, 1, 4, 'week', NULL, NULL, NULL, NULL, 6, 'week', NULL, NULL, NULL, '[IDAI-K]'),
    ('rotavirus', 'rv5', 3, 'RV-3', 'interval', NULL, NULL, 2, 4, 'week', NULL, NULL, NULL, NULL, 6, 'week', 32, 'week', NULL, '[IDAI-K]'),
    ('rotavirus', 'program', 1, 'RV-1', 'age', 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[KMK1098] p6; [IDAI-K] "Program … 2, 3, dan 4 bulan"'),
    ('rotavirus', 'program', 2, 'RV-2', 'age', 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', NULL, NULL, NULL, '[KMK1098] p6; [IDAI-K] "Program … 2, 3, dan 4 bulan"'),
    ('rotavirus', 'program', 3, 'RV-3', 'age', 4, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'month', 7, 'month', 'IDAI: "paling lambat usia 6 bulan 29 hari".', '[IDAI-K]'),
    ('influenza', 'default', 1, 'Flu-1', 'age', 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K] INFLUENZA "mulai usia 6 bulan"'),
    ('influenza', 'default', 2, 'Flu-2', 'interval', NULL, NULL, 1, 4, 'week', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'Only when Flu-1 was given before 9 years.', '[IDAI-K] "6 bulan-8 tahun, berikan 2 dosis … interval 4 minggu"'),
    ('influenza', 'default', 3, 'Yearly', 'repeat', NULL, NULL, 2, NULL, NULL, NULL, NULL, 1, 'year', NULL, NULL, NULL, NULL, 'Repeat every 1 year after the last dose.', '[IDAI-K] "pengulangan setiap tahun satu kali"; [IDAI-T]'),
    ('influenza', '9-plus', 1, 'Flu-1', 'age', 9, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'When the first dose is given at 9 years or older, the initial course is one dose.', '[IDAI-K] INFLUENZA; catalog owner decision A5'),
    ('influenza', '9-plus', 3, 'Yearly', 'repeat', NULL, NULL, 1, NULL, NULL, NULL, NULL, 1, 'year', NULL, NULL, NULL, NULL, 'Repeat every 1 year after the last dose.', '[IDAI-K] "pengulangan setiap tahun satu kali"; [IDAI-T]'),
    ('mr-mmr', 'default', 1, 'MR-1', 'age', 9, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'month', 18, 'year', 'Record whether the dose was MR or MMR. [IDAI-K]: when a child reaches 12 months without MR, give MR/MMR with the second dose 6 months later.', '[IDAI-T]; [IDAI-K] MR/MMR; [KMK1098] p6'),
    ('mr-mmr', 'default', 2, 'MR-2 (booster)', 'age', 15, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 9, 'month', 18, 'year', NULL, '[IDAI-T]; [KMK1098] p7 (18 months)'),
    ('mr-mmr', 'default', 3, 'MR-3 (booster)', 'age', 5, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'year', 18, 'year', NULL, '[IDAI-T]; [IDAI-K]; [KMK1098] p7 (7 years, school)'),
    ('je', 'default', 1, 'JE-1', 'age', 9, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 3, 'month', 18, 'year', 'Untuk daerah endemis. Program: 10 bulan ([KMK1098] p6).', '[IDAI-T] (red); [IDAI-K] JE'),
    ('je', 'default', 2, 'JE-2 (booster)', 'interval', NULL, NULL, 1, 1, 'year', NULL, NULL, NULL, NULL, 1, 'year', 18, 'year', 'The chart shows 24 months.', '[IDAI-T]; [IDAI-K] "Booster … 1-2 tahun kemudian"'),
    ('varicella', 'msd', 1, 'V-1', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 12, 'month', 18, 'year', NULL, '[IDAI-K] VARISELA; [IDAI-T]'),
    ('varicella', 'msd', 2, 'V-2', 'interval', NULL, NULL, 1, 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '3 months after V-1 at 1–12 years, or 4–8 weeks after at 13 years and over.', '[IDAI-K] VARISELA; [IDAI-T]'),
    ('varicella', 'bf', 1, 'V-1', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 12, 'month', 18, 'year', NULL, '[IDAI-K] "Vaksin varisela BF untuk 1-12 th: 1 dosis"'),
    ('varicella', 'sinovax', 1, 'V-1', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K]'),
    ('varicella', 'sinovax', 2, 'V-2', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'Optional ("1–2 dosis"; no interval stated).', '[IDAI-K]'),
    ('hepa', 'default', 1, 'HepA-1', 'age', 12, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 735, 'day', 18, 'year', 'Optimal from 12 months to 3 years (exclusive).', '[IDAI-T]; [IDAI-K] HEPATITIS A'),
    ('hepa', 'default', 2, 'HepA-2', 'interval', NULL, NULL, 1, 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, 18, 'year', NULL, '[IDAI-K] "interval min 6 bulan"'),
    ('typhoid', 'polysaccharide', 1, 'Ty-1', 'age', 2, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 1, 'year', 5, 'year', NULL, '[IDAI-T]; [IDAI-K] TIFOID "diulang tiap 3 tahun"'),
    ('typhoid', 'polysaccharide', 2, 'Ty (repeat)', 'repeat', NULL, NULL, 1, NULL, NULL, NULL, NULL, 3, 'year', NULL, NULL, NULL, NULL, NULL, '[IDAI-T]; [IDAI-K] TIFOID "diulang tiap 3 tahun"'),
    ('typhoid', 'tcv', 1, 'Ty-1', 'age', 2, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'No routine repeat. When given before 2 years, repeat at 5 years.', '[IDAI-K]'),
    ('dengue', 'default', 1, 'DEN-1', 'age', 4, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 15, 'year', NULL, NULL, NULL, '[IDAI-T]; [IDAI-K] DENGUE'),
    ('dengue', 'default', 2, 'DEN-2', 'interval', NULL, NULL, 1, 3, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K] "interval 3 bulan"'),
    ('hpv', '2-dose', 1, 'HPV-1', 'age', 9, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'BIAS: 1 dosis di SD kelas 5.', '[IDAI-K] HPV; [IDAI-T]'),
    ('hpv', '2-dose', 2, 'HPV-2', 'interval', NULL, NULL, 1, 6, 'month', NULL, NULL, NULL, NULL, 6, 'month', NULL, NULL, NULL, '[IDAI-K] HPV; [IDAI-T]'),
    ('hpv', '3-dose-bivalent', 1, 'HPV-1', 'age', 15, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'BIAS: 1 dosis di SD kelas 5.', '[IDAI-K]'),
    ('hpv', '3-dose-bivalent', 2, 'HPV-2', 'interval', NULL, NULL, 1, 1, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K]'),
    ('hpv', '3-dose-bivalent', 3, 'HPV-3', 'interval', NULL, NULL, 1, 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K]'),
    ('hpv', '3-dose-quadri-nona', 1, 'HPV-1', 'age', 15, 'year', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'BIAS: 1 dosis di SD kelas 5.', '[IDAI-K]'),
    ('hpv', '3-dose-quadri-nona', 2, 'HPV-2', 'interval', NULL, NULL, 1, 2, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K]'),
    ('hpv', '3-dose-quadri-nona', 3, 'HPV-3', 'interval', NULL, NULL, 1, 6, 'month', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, '[IDAI-K]')
) AS v(vaccine_code, series_code, number, label, timing, age_value, age_unit, after_number,
       interval_value, interval_unit, start_value, start_unit, every_value, every_unit,
       late_value, late_unit, max_value, max_unit, notes, source_ref)
JOIN immunization_series s ON s.vaccine_code = v.vaccine_code AND s.code = v.series_code
JOIN immunization_schedules schedule ON schedule.id = s.schedule_id AND schedule.code = 'idai-2027'
ON CONFLICT (series_id, dose_number) DO NOTHING;

INSERT INTO immunization_combinations (code, label, source_ref) VALUES
    ('pentavalen', 'Pentavalen (DPT-HB-Hib)', '[KMK1098] p6–7'),
    ('heksavalen', 'Heksavalen (DPT-HB-Hib-IPV)', '[KMK345] via Kemenkes releases; [IDAI-K] DTP and POLIO'),
    ('mmrv', 'MMRV', '[IDAI-K] VARISELA')
ON CONFLICT (code) DO NOTHING;

INSERT INTO immunization_combination_components (combination_code, schedule_id, vaccine_code)
SELECT v.combination_code, s.id, v.vaccine_code
FROM immunization_schedules s
CROSS JOIN (VALUES
    ('pentavalen', 'dtp'),
    ('pentavalen', 'hb'),
    ('pentavalen', 'hib'),
    ('heksavalen', 'dtp'),
    ('heksavalen', 'hb'),
    ('heksavalen', 'hib'),
    ('heksavalen', 'ipv'),
    ('mmrv', 'mr-mmr'),
    ('mmrv', 'varicella')
) AS v(combination_code, vaccine_code)
WHERE s.code = 'idai-2027'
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
