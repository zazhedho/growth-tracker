import assert from "node:assert/strict";
import test from "node:test";

test("labels all six API statuses with distinct icons and a tone", async () => {
  const { statusMeta } = await import("./immunization.js");
  const statuses = {
    belum_waktunya: "Belum waktunya",
    sudah_bisa: "Sudah bisa",
    terlambat: "Terlambat",
    lewat_batas: "Lewat batas",
    sudah: "Sudah",
    tidak_diperlukan: "Tidak diperlukan",
  };
  const icons = Object.entries(statuses).map(([status, label]) => {
    const meta = statusMeta(status);
    assert.equal(meta.label, label);
    assert.ok(meta.icon);
    assert.ok(meta.tone);
    return meta.icon;
  });
  assert.equal(new Set(icons).size, 6);
});

test("formats age, interval and recurring durations in Indonesian", async () => {
  const { ageLabel } = await import("./immunization.js");
  assert.equal(ageLabel({ value: 2, unit: "month" }), "usia 2 bulan");
  assert.equal(ageLabel({ value: 6, unit: "week", kind: "interval" }), "6 minggu");
  assert.equal(ageLabel({ value: 1, unit: "year", kind: "repeat" }), "setiap 1 tahun");
  assert.equal(ageLabel({ value: 0, unit: "day" }), "saat lahir");
});

const pentavalen = { code: "pentavalen", label: "Pentavalen", components: ["hb", "dtp", "hib"] };
const heksavalen = { code: "heksavalen", label: "Heksavalen", components: ["hb", "dtp", "hib", "ipv"] };
const mmrv = { code: "mmrv", label: "MMRV", components: ["mr-mmr", "varicella"] };
const dose = (code, number, due, overrides) => ({
  vaccine_code: code, dose_number: number, label: code + "-" + number, occurrence: 1, due_on: due,
  status: "sudah_bisa", ...overrides,
});
const viewOf = (doses, series_options = {}) => ({
  combinations: [pentavalen, heksavalen, mmrv], bands: [{ doses }], series_options,
});
const birth = "2026-01-01";

test("uses the API combination options and filters by vaccine when requested", async () => {
  const { combinationOptions } = await import("./immunization.js");
  const view = viewOf([]);
  assert.deepEqual(combinationOptions(view), [pentavalen, heksavalen, mmrv]);
  assert.deepEqual(combinationOptions(view, "ipv"), [heksavalen]);
});

test("previews the first eligible dose per component on the recorded date", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const hb = dose("hb", 1, "2026-03-02", { record: { given_on: "2026-03-02" } });
  const hb2 = dose("hb", 2, "2026-04-01");
  const dtp = dose("dtp", 1, "2026-03-02", { status: "terlambat" });
  const hib = dose("hib", 1, "2026-05-01");
  assert.deepEqual(combinationDoses(viewOf([hb, hb2, dtp, hib]), pentavalen, birth, "2026-04-01")
    .map((item) => item.label), ["hb-2", "dtp-1"]);
});

test("uses the alternate Heksavalen IPV timing only before a series is saved", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const ipv = dose("ipv", 1, "2026-05-01");
  const options = [{ code: "default" }, { code: "dtpa-2-4-6" }];
  assert.deepEqual(combinationDoses(viewOf([ipv], { ipv: options }), heksavalen, birth, "2026-03-02")
    .map((item) => item.label), ["ipv-1"]);
  assert.deepEqual(combinationDoses(viewOf([ipv]), heksavalen, birth, "2026-03-02"), []);
});

test("waits for the Varisela product and omits doses that are not due", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const view = viewOf([
    dose("mr-mmr", 1, "2026-09-28"),
    dose("varicella", 1, "2026-12-27", { requires_series_choice: true }),
  ]);
  assert.deepEqual(combinationDoses(view, mmrv, birth, "2026-10-28"), []);
  assert.deepEqual(combinationDoses(view, mmrv, birth, "2026-10-28", "msd").map((item) => item.label), ["mr-mmr-1"]);
});

test("uses the selected date for expired doses and rejects a combination that reverses record order", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const hb0 = dose("hb", 0, birth, { status: "lewat_batas" });
  const later = dose("hb", 1, "2026-03-02", { record: { given_on: "2026-01-03" } });
  assert.deepEqual(combinationDoses(viewOf([hb0]), pentavalen, birth, "2026-01-30"), [hb0]);
  assert.deepEqual(combinationDoses(viewOf([hb0]), pentavalen, birth, "2026-01-31"), []);
  assert.deepEqual(combinationDoses(viewOf([hb0, later]), pentavalen, birth, "2026-01-04"), []);
});

test("uses scheduled ages and prerequisite hints from the dose view", async () => {
  const { doseTiming } = await import("./immunization.js");
  assert.equal(doseTiming(dose("hb", 1, "2026-03-02"), birth), "usia 2 bulan");
  assert.equal(doseTiming(dose("varicella", 2, null, { awaiting_dose: 1 }), birth), "Setelah dosis 1");
  assert.equal(doseTiming(dose("typhoid", 1, "2026-09-28", { occurrence: 2 }), birth), "setiap 3 tahun");
});

test("keeps a server-reported cutoff when a combination series has no published cutoff", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const ipv = dose("ipv", 1, "2026-05-01", { status: "lewat_batas" });
  const dtp = dose("dtp", 1, "2026-03-02");
  const options = [{ code: "default" }, { code: "dtpa-2-4-6" }];
  const view = viewOf([ipv, dtp], { ipv: options });
  assert.deepEqual(combinationDoses(view, heksavalen, birth, "2026-10-28"), [dtp]);
});

test("previews an alternate product with no cutoff", async () => {
  const { combinationDoses } = await import("./immunization.js");
  const mr = dose("mr-mmr", 1, "2026-09-28");
  const varicella = dose("varicella", 1, "2026-12-27", { requires_series_choice: true, series_code: "bf" });
  const view = viewOf([mr, varicella]);
  assert.deepEqual(combinationDoses(view, mmrv, birth, "2027-01-01", "bf"), [mr, varicella]);
  assert.deepEqual(combinationDoses(view, mmrv, birth, "2027-01-01", "sinovax"), [mr, varicella]);
});
