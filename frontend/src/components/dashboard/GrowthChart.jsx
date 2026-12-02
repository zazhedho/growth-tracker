import { useEffect, useMemo, useRef, useState } from "react";
import { ageInMonths, formatNumber } from "../../utils/dates";
import { growthTicks, metrics } from "../../utils/measurements";
import { SectionLoadError } from "../common/Feedback";

export default function GrowthChart({ child, records, curves, tone, retryCurves }) {
  const [metric, setMetric] = useState("weight_kg");
  const [drawFailed, setDrawFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const chart = useRef(null);

  const standard = curves?.[child.sex]?.[metric];
  const series = useMemo(() => records.filter((row) => row[metric] != null).map((row) => [
    ageInMonths(child.birth_date, row.measured_on), row[metric],
  ]), [child.birth_date, records, metric]);
  const plotted = useMemo(() => series.filter(([months]) => months >= 0 && months <= 24), [series]);

  useEffect(() => {
    const canvas = chart.current;
    const draw = () => {
      if (canvas.clientWidth <= 0) return;
      try {
        drawChart(canvas, standard, plotted, metrics[metric].unit, tone);
        setDrawFailed(false);
      } catch {
        setDrawFailed(true);
      }
    };
    draw();
    let active = true;
    document.fonts.ready.then(() => { if (active) draw(); }).catch(() => {
      if (active) setDrawFailed(true);
    });
    const watcher = new ResizeObserver(draw);
    watcher.observe(canvas);
    return () => {
      active = false;
      watcher.disconnect();
    };
  }, [metric, standard, plotted, tone, attempt]);

  function retry() {
    if (curves === null) retryCurves();
    setAttempt((current) => current + 1);
  }

  return (
    <section className="sheet" aria-labelledby="growth-title">
      <div className="section-header">
        <h2 id="growth-title">Pertumbuhan</h2>
        <fieldset className="metric-tabs">
          <legend>Indikator pertumbuhan</legend>
          {Object.entries(metrics).map(([key, item]) => (
            <button key={key} type="button" aria-pressed={metric === key} aria-label={item.label}
              onClick={() => setMetric(key)}>{item.tab}</button>
          ))}
        </fieldset>
      </div>
      <figure className="chart-wrap"
        aria-label={metrics[metric].label + " menurut usia, dengan rujukan WHO dari 0 sampai 24 bulan"}>
        <canvas ref={chart} id="chart" />
      </figure>
      <p className="chart-legend">
        <span className="legend-item"><span className="key" aria-hidden="true" />Pengukuran anak</span>
        {standard && <span className="legend-item"><span className="key who-key" aria-hidden="true" />{" "}
          <span className="who-legend-full">Rujukan WHO (−2 SD, median, +2 SD)</span>
          <span className="mobile-copy" aria-hidden="true">Rujukan WHO (±2 SD)</span>
        </span>}
      </p>
      {drawFailed && <SectionLoadError onRetry={retry}>Grafik pertumbuhan belum bisa ditampilkan.</SectionLoadError>}
      {!drawFailed && curves === null && <SectionLoadError onRetry={retryCurves}>Kurva rujukan belum bisa dimuat.</SectionLoadError>}
      {plotted.length < series.length && <p className="muted">Pengukuran setelah usia 24 bulan tersedia di riwayat.</p>}
      {curves === undefined && <output className="status-text muted">Memuat kurva WHO…</output>}
    </section>
  );
}

function drawChart(canvas, standard, plotted, unit, tone) {
  const ctx = canvas.getContext("2d");
  const width = canvas.clientWidth, height = canvas.clientHeight;
  const scale = window.devicePixelRatio || 1;
  canvas.width = width * scale;
  canvas.height = height * scale;
  ctx.scale(scale, scale);
  const plot = { left: 48, top: 29, right: width - 16, bottom: height - 46 };
  const values = [...(standard?.flat() || []), ...plotted.map((point) => point[1])];
  if (values.length === 0) return;
  const ticks = growthTicks(Math.min(...values), Math.max(...values));
  const yMin = ticks[0], yMax = ticks.at(-1);
  const x = (age) => plot.left + age / 24 * (plot.right - plot.left);
  const y = (value) => plot.bottom - (value - yMin) / (yMax - yMin) * (plot.bottom - plot.top);
  const style = getComputedStyle(canvas);
  ctx.strokeStyle = style.getPropertyValue("--line").trim();
  ctx.fillStyle = style.getPropertyValue("--muted").trim();
  ctx.font = `15px ${style.fontFamily}`;
  ctx.textAlign = "right";
  ctx.fillText(unit, plot.left - 7, 13);
  for (const value of ticks) {
    ctx.beginPath();
    ctx.moveTo(plot.left, y(value));
    ctx.lineTo(plot.right, y(value));
    ctx.stroke();
    ctx.fillText(formatNumber.format(value), plot.left - 6, y(value) + 4);
  }
  ctx.textAlign = "center";
  for (let age = 0; age <= 24; age += width < 420 ? 6 : 3) {
    ctx.fillText(age, x(age), plot.bottom + 18);
  }
  ctx.fillText("Usia (bulan)", (plot.left + plot.right) / 2, height - 6);

  function line(points, color, weight, dashed) {
    ctx.beginPath();
    ctx.strokeStyle = color;
    ctx.lineWidth = weight;
    ctx.setLineDash(dashed ? [5, 4] : []);
    points.forEach(([age, value], index) => {
      if (index === 0) ctx.moveTo(x(age), y(value));
      else ctx.lineTo(x(age), y(value));
    });
    ctx.stroke();
  }
  if (standard) {
    const reference = style.getPropertyValue("--chart-reference").trim();
    for (let column = 0; column < 3; column++) {
      line(standard.map((row, age) => [age, row[column]]), reference, 1.3, column !== 1);
    }
  }
  line(plotted, tone, 3, false);
  ctx.fillStyle = tone;
  for (const [index, [age, value]] of plotted.entries()) {
    ctx.beginPath();
    ctx.arc(x(age), y(value), index === plotted.length - 1 ? 5.5 : 3.5, 0, 2 * Math.PI);
    ctx.fill();
  }
}
