# Immunization catalog: IDAI 2027 with programme flags

This is the source for the `immunization_*` seed migration. **The owner must approve it before the migration is written.** A paediatrician should check it too.

## Sources

- **[IDAI-T] / [IDAI-K]**: *Jadwal Imunisasi Anak Usia 0–18 Tahun, Rekomendasi IDAI Tahun 2027*. IDAI posted it on 30 Nov 2026 at https://www.idai.or.id/artikel/klinik/imunisasi/jadwal-imunisasi-anak-idai-2027 (PDF `wp-content/uploads/2026/jadwal-imunisasi-2027-final.pdf`).
  - Page 1 is the table, **[IDAI-T]**.
  - Page 2 is the "Keterangan" notes, **[IDAI-K]**.
- **[KMK1098]**: Kepmenkes RI No. HK.01.07/MENKES/1098/2024 *Jenis dan Jadwal Imunisasi Program*, Lampiran, pages 6–7 (https://jdih.kemkes.go.id/storage/documents/pdfs/2024kepmenkes1098.pdf).
- **[KMK345]**: Kepmenkes RI No. HK.01.07/MENKES/345/2025 *Pelaksanaan Program Imunisasi Diphteria, Pertussis, Tetanus, Hepatitis B, Haemophilus Influenzae Type B, Inactivated Poliomyelitis*, set 18 April 2025 (https://jdih.kemkes.go.id/storage/documents/pdfs/2025kepmenkes345.pdf). Diktum KESATU names the vaccine "DPT-HB-Hib-IPV (Heksavalen)". Diktum KEDUA says it "merupakan peralihan dari imunisasi DPT-HB-Hib dan Inactivated Polio Vaccine (IPV)". The decree gives no ages; Diktum KEENAM leaves them to a technical guideline (juknis) from the Dirjen for disease control, so the catalog keeps the [KMK1098] ages.
- **[KMK932]**: Kepmenkes RI No. HK.01.07/MENKES/932/2025, set 29 September 2025, amends KESATU of [KMK345]: DIY, Bali, NTB and the Papua provinces from 2025, and every district in Indonesia from 2026 (https://jdih.kemkes.go.id/storage/documents/pdfs/2025kepmenkes932.PDF).

## How the IDAI table is read

[IDAI-T] gives the reading rule, quoted: *"misal '2' berarti mulai usia 2 bulan (60 hari) sampai dengan 2 bulan 29 hari (89 hari)."* Each age column therefore runs from its start up to the next column's start. **IDAI counts a month as 30 days.** See Ambiguity A1.

The cell colours mean the following, and map to the catalog fields like this:

| Colour | IDAI meaning | Catalog field |
|---|---|---|
| Teal | Primer | the optimal window, so `recommended` → `late_after` |
| Yellow | Catch-up | up to `max_age` |
| Light green | Booster | |
| Red | Di daerah endemis | regional |
| Orange | Untuk anak dengan risiko tinggi | not seeded; it shows as a note |

- The **late** point is the end of the optimal (teal or booster) window.
- The **"Lewat batas"** point is the end of the last catch-up (yellow) cell. A dose with no catch-up cell has no `max_age`, unless [IDAI-K] states a "paling lambat".

## Vaccines

| code | name | programme [KMK] | regional | notes |
|---|---|---|---|---|
| `hb` | Hepatitis B | yes. HB-0 is in [KMK1098] p6. Doses 1–3 are given via DPT-HB-Hib, now heksavalen. The booster is given via DPT-HB-Hib at 18 months ([KMK1098] p7). | – | |
| `polio-opv` | Polio tetes (bOPV) | yes, at 0–1, 2, 3 and 4 months ([KMK1098] p6) | – | |
| `ipv` | Polio suntik (IPV) | yes, at 4 and 9 months ([KMK1098] p6). Heksavalen (DPT-HB-Hib-IPV) replaces DPT-HB-Hib and IPV: some provinces from 2025, nationwide from 2026 ([KMK345] Diktum KESATU–KEDUA, [KMK932]). | – | IDAI shows IPV only in its note: "minimal 2x IPV … usia 4 dan 9 bulan" [IDAI-K]. |
| `bcg` | BCG | yes, at 1 month ([KMK1098] p6) | – | |
| `dtp` | DPT / Td / Tdap | yes, via DPT-HB-Hib or heksavalen at 2, 3 and 4 months, plus 18 months; DT at 7 years and Td at 8 and 11 years (school, [KMK1098] p7) | – | |
| `hib` | Hib | yes, via DPT-HB-Hib or heksavalen | – | |
| `pcv` | Pneumokokus (PCV) | yes, at 2, 3 and 12 months ([KMK1098] p6–7) | – | |
| `rotavirus` | Rotavirus | yes, at 2, 3 and 4 months ([KMK1098] p6) | – | |
| `influenza` | Influenza | no | – | |
| `mr-mmr` | Campak-Rubela (MR) / MMR | MR yes, at 9 and 18 months, and at 7 years at school ([KMK1098] p6–7) | – | MR and MMR fill the same doses, so they are one vaccine with a product note. |
| `je` | Japanese encephalitis (JE) | yes, at 10 months, "hanya … daerah tertentu" ([KMK1098] p6) | yes | |
| `varicella` | Varisela | no | – | |
| `hepa` | Hepatitis A | no | – | |
| `typhoid` | Tifoid | no | – | |
| `dengue` | Dengue | no | – | |
| `hpv` | HPV | yes, for girls at 11 and 12 years (grade 5 and 6) ([KMK1098] p7) | – | [IDAI-K] says "BIAS … 1 dosis pada SD kelas 5". See A6. |

## Series and doses

Ages are given as IDAI writes them. "→" marks the end of a window, which is exclusive, following IDAI's column rule.

### Hepatitis B: series `default`

| dose | timing | optimal (late after) | catch-up until (max) | source |
|---|---|---|---|---|
| HB-0 | at birth, "< 24 jam" | → 24 hours | → 1 month (the chart shows catch-up only in the 1-month column before HB-1) | [IDAI-T] row Hepatitis B; [IDAI-K] HEPATITIS B; [KMK1098] p6 |
| HB-1 | 2 months | → 3 months | → 18 years | [IDAI-T] |
| HB-2 | 3 months | → 4 months | → 18 years | [IDAI-T] |
| HB-3 | 4 months | → 5 months | → 18 years | [IDAI-T] |
| HB-4 (booster) | 18 months | → 24 months | → 18 years | [IDAI-T]; [KMK1098] p7 |

**Notes:**
- [IDAI-K]: the birth dose should still be given after 7 days, though it works less well.
- Babies under 2000 g wait until 1 month old, unless the mother is HBsAg positive.
- These clinical exceptions are shown as notes, not modelled.

### Polio

**`polio-opv`, series `default`:**

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| OPV-0 | at birth (discharge) | → 2 months (the chart's "0" spans Lahir and 1) | → 2 months | [IDAI-T]; [IDAI-K] POLIO; [KMK1098] |
| OPV-1 | 2 months | → 3 months | → 18 years | [IDAI-T] |
| OPV-2 | 3 months | → 4 months | → 18 years | [IDAI-T] |
| OPV-3 | 4 months | → 5 months | → 18 years | [IDAI-T] |
| OPV-4 (booster) | 18 months | → 24 months | → 18 years | [IDAI-T] |

**`ipv`, series `default`:**

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| IPV-1 | 4 months | → 5 months | – (none stated) | [IDAI-K] POLIO "usia 4 dan 9 bulan"; [KMK1098] p6 |
| IPV-2 | 9 months | → 12 months | – | same |

### BCG: series `default`

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| BCG | at birth, "sebelum berusia 1 bulan" | → 1 month | → 15 months (the yellow cells end at the "12" column) | [IDAI-T] row BCG; [IDAI-K] BCG |

[IDAI-K]: from 3 months of age, a tuberculin test is needed first. This is shown as a note on the dose. See A3.

### DPT: series `default`

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| DPT-1 | 2 months (min 6 weeks) | → 3 months | → 5 years (the yellow cells reach the "4" column) | [IDAI-T]; [IDAI-K] DTP |
| DPT-2 | 3 months | → 4 months | → 5 years | [IDAI-T] |
| DPT-3 | 4 months | → 5 months | → 5 years | [IDAI-T] |
| DPT-4 (booster) | 18 months | → 24 months | → 5 years | [IDAI-T]; [KMK1098] p7 |
| DPT-5 (booster) | 5 years | → 8 years (the "5" booster spans 5–7) | → 10 years (yellow 8–9) | [IDAI-T]; [IDAI-K] "5-7 tahun" |
| Td/Tdap (booster) | 10 years | → 19 years (booster to 18) | – | [IDAI-T]; [IDAI-K] "10-18 tahun"; [KMK1098] p7 (DT at 7 years, Td at 8 and 11 years) |

[IDAI-K] also allows DTPa heksavalen at 2, 4 and 6 months. See A4.

### Hib: series `default`

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| Hib-1 | 2 months | → 3 months | → 6 years (the yellow cells end at "5") | [IDAI-T]; [IDAI-K] HIB |
| Hib-2 | 3 months | → 4 months | → 6 years | [IDAI-T] |
| Hib-3 | 4 months | → 5 months | → 6 years | [IDAI-T] |
| Hib-4 (booster) | 18 months | → 24 months | → 6 years | [IDAI-T]; [IDAI-K] "booster usia 18 bulan" |

### PCV: series selected by the parent (selector `product`)

**`idai-3p1` (the IDAI schedule, as at a clinic):**

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| PCV-1 | 2 months | → 3 months | → 6 years | [IDAI-T]; [IDAI-K] PCV "usia 2, 4 dan 6 bulan" |
| PCV-2 | 4 months | → 5 months | → 6 years | same |
| PCV-3 | 6 months | → 9 months | → 6 years | same |
| PCV-4 (booster) | 12 months | → 18 months ("12-15 bulan") | → 6 years | [IDAI-T]; [IDAI-K] |

**`program-2p1` (the government programme, as at posyandu or puskesmas):**

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| PCV-1 | 2 months | → 3 months | → 6 years | [KMK1098] p6; [IDAI-K] "PCV13 … usia 2, 3 dan 12 bulan" |
| PCV-2 | 3 months | → 4 months | → 6 years | same |
| PCV-3 (booster) | 12 months | → 15 months | → 6 years | [KMK1098] p7 |

**Notes:**
- [IDAI-K] gives late-start rules: start at 7–12 months → 2 doses plus a booster; at 1–2 years → 2 doses; at 2–5 years → PCV10 2 doses, or PCV13/15/20 1 dose.
- Children over 5 at high risk (the orange cells) get 1 dose.
- These are shown as notes and not modelled. See A5.

### Rotavirus: series selected by product (selector `product`)

**`rv1` (monovalent, 2 doses):**

| dose | timing | optimal | max | source |
|---|---|---|---|---|
| RV-1 | 6 weeks | → 13 weeks ("6-12 minggu") | → 13 weeks | [IDAI-K] ROTAVIRUS |
| RV-2 | at least 4 weeks after RV-1 | – | "paling lambat usia 24 minggu" → 24 weeks | same |

**`rv5` (pentavalent, 3 doses):**

| dose | timing | optimal | max | source |
|---|---|---|---|---|
| RV-1 | 6 weeks | → 13 weeks | → 13 weeks | [IDAI-K] |
| RV-2 | 4 weeks after RV-1 (interval "4-10 minggu") | → 10 weeks after | – | same |
| RV-3 | 4 weeks after RV-2 | → 10 weeks after | "paling lambat usia 32 minggu" → 32 weeks | same |

**`program` (3 doses):**

| dose | timing | optimal | max | source |
|---|---|---|---|---|
| RV-1 | 2 months | → 3 months | – | [KMK1098] p6; [IDAI-K] "Program … 2, 3, dan 4 bulan" |
| RV-2 | 3 months | → 4 months | – | same |
| RV-3 | 4 months | → 5 months | "paling lambat usia 6 bulan 29 hari" → 7 months | [IDAI-K] |

### Influenza: series `default` (the 2-dose start applies only when first given at 6 months–8 years)

| dose | timing | optimal | max | source |
|---|---|---|---|---|
| Flu-1 | 6 months | – | – | [IDAI-K] INFLUENZA "mulai usia 6 bulan" |
| Flu-2 | 4 weeks after Flu-1, only when Flu-1 was given before 9 years | – | – | [IDAI-K] "6 bulan-8 tahun, berikan 2 dosis … interval 4 minggu" |
| Yearly | repeat every 1 year after the last dose | – | – | [IDAI-K] "pengulangan setiap tahun satu kali"; [IDAI-T] |

### MR / MMR: series `default` (the record notes whether the dose was MR or MMR)

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| MR-1 | 9 months | → 12 months | → 18 years | [IDAI-T]; [IDAI-K] MR/MMR; [KMK1098] p6 |
| MR-2 (booster) | 15 months ("15-18 bulan") | → 24 months | → 18 years | [IDAI-T]; [KMK1098] p7 (18 months) |
| MR-3 (booster) | 5 years ("5-7 tahun") | → 8 years | → 18 years | [IDAI-T]; [IDAI-K]; [KMK1098] p7 (7 years, school) |

[IDAI-K]: when a child reaches 12 months without MR, give MR/MMR with the second dose 6 months later. See A5.

### JE (regional): series `default`

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| JE-1 | 9 months | → 12 months | → 18 years | [IDAI-T] (red); [IDAI-K] JE |
| JE-2 (booster) | 1–2 years after JE-1 (the chart shows 24 months) | → 2 years after | → 18 years | [IDAI-T]; [IDAI-K] "Booster … 1-2 tahun kemudian" |

[KMK1098] gives JE at 10 months. See A2.

### Varisela: series selected by product (selector `product`)

| series | doses | source |
|---|---|---|
| `msd` | V-1 at 12 months (optimal → 24 months, catch-up → 18 years); V-2 3 months after V-1 at 1–12 years, or 4–8 weeks after at 13 years and over | [IDAI-K] VARISELA; [IDAI-T] |
| `bf` | V-1 only, at 12 months (optimal → 24 months, catch-up → 18 years) | [IDAI-K] "Vaksin varisela BF untuk 1-12 th: 1 dosis" |
| `sinovax` | V-1 at 12 months, with an optional V-2 ("1–2 dosis"; no interval stated) | [IDAI-K] |

### Hepatitis A: series `default`

| dose | timing | optimal | catch-up until | source |
|---|---|---|---|---|
| HepA-1 | 12 months | → 3 years (teal spans 12–24 months) | → 18 years | [IDAI-T]; [IDAI-K] HEPATITIS A |
| HepA-2 | at least 6 months after HepA-1 | – | → 18 years | [IDAI-K] "interval min 6 bulan" |

### Tifoid: series selected by product (selector `product`)

| series | doses | source |
|---|---|---|
| `polysaccharide` | Ty-1 at 2 years (optimal → 3 years, catch-up → 5 years); then every 3 years | [IDAI-T]; [IDAI-K] TIFOID "diulang tiap 3 tahun" |
| `tcv` | Ty-1 from 2 years; no repeat. When given before 2 years, repeat at 5 years. | [IDAI-K] |

### Dengue: series `default`

| dose | timing | optimal | max | source |
|---|---|---|---|---|
| DEN-1 | 4 years | → 19 years (teal spans 4–18) | – | [IDAI-T]; [IDAI-K] DENGUE |
| DEN-2 | 3 months after DEN-1 | – | – | [IDAI-K] "interval 3 bulan" |

### HPV: series by age at first dose (selector `age_at_first_dose`)

| series | rule | source |
|---|---|---|
| `2-dose` (first dose at 9–14 years) | HPV-1 from 9 years; HPV-2 6–12 months after | [IDAI-K] HPV; [IDAI-T] |
| `3-dose-bivalent` (≥15 years) | 0, 1 and 6 months | [IDAI-K] |
| `3-dose-quadri-nona` (≥15 years) | 0, 2 and 6 months | [IDAI-K] |

## Combinations (one "Tandai sudah" records each component's next due dose)

| code | label | components | source |
|---|---|---|---|
| `pentavalen` | Pentavalen (DPT-HB-Hib) | `dtp`, `hb`, `hib` | [KMK1098] p6–7 |
| `heksavalen` | Heksavalen (DPT-HB-Hib-IPV) | `dtp`, `hb`, `hib`, `ipv` | [KMK345] Diktum KESATU–KEDUA; [KMK932]; [IDAI-K] DTP and POLIO |
| `mmrv` | MMRV | `mr-mmr`, `varicella` | [IDAI-K] VARISELA |

## Owner decisions (2026-12-02): every recommendation below is approved

- Display labels use DPT per Kemenkes and Buku KIA. The vaccine code stays `dtp`.
- **A1:** schedule math uses IDAI's rule of 1 month = 30 days and 1 year = 365 days. The displayed child age stays calendar-based.
- **A2:** rotavirus and PCV get parent-selectable series. JE uses IDAI's 9 months, with a programme note ("Program: 10 bulan").
- **A3:** BCG `max_age` is 15 months. From 3 months the dose shows the note "perlu uji tuberkulin terlebih dahulu".
- **A4:** an extra series `dtpa-2-4-6` is added for `dtp`, `hb`, `hib` and `ipv`:
  - doses 1–3 at 2, 4 and 6 months, each optimal window ending 1 month after its start;
  - the booster at 18 months;
  - catch-up limits as in the default series.
- **A5:** late-start and catch-up rules are shown as notes. Only the influenza age split (before or after 9 years) is modelled.
- **A6:** HPV uses IDAI's series, with the programme note "BIAS: 1 dosis di SD kelas 5".
- **A7:** fetch the official PDF of Kepmenkes 345/2025 before release, if it is available. *Done:* the texts of [KMK345] and [KMK932] were read from JDIH. They confirm the heksavalen components and rollout, and give no schedule ages.

## Ambiguities (as found, resolved above)

- **A1, month length.**
  - IDAI's reading rule defines "2 bulan" as **60 days** (30-day months). The approved design said calendar months (the clamped rule).
  - At the edges they can differ by about 1–3 days. For example, a child born on 31 January is "1 bulan" on 28 February by the calendar, but only on 2 March by IDAI's 30-day rule.
  - *Recommendation:* follow IDAI's 30-day rule for the schedule math, because that is how the source is meant to be read. The displayed age ("10 bulan 1 minggu 4 hari") stays calendar-based.
- **A2, different ages in the two sources.**
  - Rotavirus: IDAI's monovalent and pentavalent series start at 6 weeks, while the programme gives it at 2, 3 and 4 months.
  - PCV: IDAI uses 2, 4 and 6 months plus a booster at 12–15 months, while the programme uses 2, 3 and 12 months.
  - JE: IDAI gives the first dose at 9 months, the programme at 10 months.
  - Rotavirus and PCV are therefore modelled as parent-selectable series. For JE, *recommendation:* use IDAI's 9 months and mention the programme's 10 months in the note.
- **A3, BCG catch-up end.**
  - The yellow cells end at the "12" column, which means before 15 months by the reading rule.
  - [IDAI-K] separately says that from 3 months a tuberculin test is needed first.
  - *Recommendation:* set `max_age` to 15 months, and show a note on the dose from 3 months onward.
- **A4, the DTPa heksavalen alternative at 2, 4 and 6 months.**
  - The catalog uses the 2, 3 and 4 month path, which is both the programme's and the chart's.
  - A child on the 2, 4, 6 path would show DPT-2 as "Terlambat" at 4 months.
  - *Recommendation:* add a `dtpa-2-4-6` series for `dtp`, `hb`, `hib` and `ipv`. Or accept this edge case for now.
- **A5, catch-up and "late start" rules.**
  - These cover PCV started late, MR started after 12 months, and influenza first given at 9 years or older.
  - They are rich conditional rules. The catalog shows them as notes, and only the influenza age split is modelled.
  - *Recommendation:* keep them as notes for this release.
- **A6, HPV at school.** The programme gives 1 dose (IDAI note: "BIAS … 1 dosis pada SD kelas 5"), while [KMK1098] lists grades 5 and 6. *Recommendation:* use the IDAI series and add a programme note.
- **A7, Kepmenkes 345/2025.** Resolved. The official texts of [KMK345] and [KMK932] confirm DPT-HB-Hib-IPV and the nationwide switch from 2026. Ages stay on [KMK1098] until the juknis is published.
