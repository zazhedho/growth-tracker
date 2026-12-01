import { useEffect, useMemo, useRef, useState } from "react";
import { ageInMonths, formatNumber } from "../../utils/dates";
import { metrics } from "../../utils/measurements";

export default function GrowthChart({ child, records, children }) {
  const [metric, setMetric] = useState("weight_kg");
  const [curves, setCurves] = useState(undefined);
  const chart = useRef(null);

  useEffect(() => {
    const controller = new AbortController();
    fetch("/who-curves.json", { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error();
        return response.json();
      }).then(setCurves).catch(() => {
        if (!controller.signal.aborted) setCurves(null);
      });
    return () => controller.abort();
  }, []);

  const standard = curves?.[child.sex]?.[metric];
  const series = useMemo(() => records.filter((row) => row[metric] != null).map((row) => [
    ageInMonths(child.birth_date, row.measured_on), row[metric],
  ]), [child.birth_date, records, metric]);
  const plotted = useMemo(() => series.filter(([months]) => months >= 0 && months <= 24), [series]);

  useEffect(() => {
    const canvas = chart.current;
    const draw = () => {
      if (canvas.clientWidth > 0) drawChart(canvas, standard, plotted, metrics[metric].unit);
    };
    draw();
    const watcher = new ResizeObserver(draw);
    watcher.observe(canvas);
    return () => watcher.disconnect();
  }, [metric, standard, plotted]);

  return (
    <section className="sheet" aria-labelledby="growth-title">
      <div className="section-header">
        <h2 id="growth-title">Pertumbuhan</h2>
        <label>Indikator
          <select value={metric} onChange={(event) => setMetric(event.target.value)}>
            {Object.entries(metrics).map(([key, item]) => <option key={key} value={key}>{item.label}</option>)}
          </select>
        </label>
      </div>
      <div className="chart-wrap">
        <canvas ref={chart} id="chart" role="img"
          aria-label={metrics[metric].label + " menurut usia, dengan rujukan WHO dari 0 sampai 24 bulan"} />
      </div>
      <p className="chart-legend">
        <span className="legend-item"><span className="key" aria-hidden="true" />Pengukuran anak</span>
        {standard && <span className="legend-item"><span className="key who-key" aria-hidden="true" />
          Rujukan WHO (−2 SD, median, +2 SD)
        </span>}
      </p>
      {curves === null && <p className="muted">Kurva rujukan belum bisa dimuat.</p>}
      {plotted.length < series.length && <p className="muted">Pengukuran setelah usia 24 bulan tersedia di riwayat.</p>}
      {children}
    </section>
  );
}

function drawChart(canvas, standard, plotted, unit) {
  const ctx = canvas.getContext("2d");
  const width = canvas.clientWidth, height = canvas.clientHeight;
  const scale = window.devicePixelRatio || 1;
  canvas.width = width * scale;
  canvas.height = height * scale;
  ctx.scale(scale, scale);
  const plot = { left: 38, top: 23, right: width - 16, bottom: height - 46 };
  const values = [...(standard?.flat() || []), ...plotted.map((point) => point[1])];
  if (values.length === 0) return;
  const min = Math.min(...values), max = Math.max(...values);
  const pad = Math.max((max - min) * 0.07, .5);
  const yMin = Math.max(0, min - pad), yMax = max + pad;
  const x = (age) => plot.left + age / 24 * (plot.right - plot.left);
  const y = (value) => plot.bottom - (value - yMin) / (yMax - yMin) * (plot.bottom - plot.top);
  ctx.strokeStyle = "#d9e0d6";
  ctx.fillStyle = "#50635a";
  ctx.font = "12px system-ui";
  ctx.textAlign = "right";
  ctx.fillText(unit, plot.left - 7, 12);
  for (let i = 0; i <= 4; i++) {
    const value = yMin + i * (yMax - yMin) / 4;
    ctx.beginPath();
    ctx.moveTo(plot.left, y(value));
    ctx.lineTo(plot.right, y(value));
    ctx.stroke();
    ctx.fillText(formatNumber.format(Math.round(value * 10) / 10), plot.left - 6, y(value) + 4);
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
    for (let column = 0; column < 3; column++) {
      line(standard.map((row, age) => [age, row[column]]), "#82988a", 1.3, column !== 1);
    }
  }
  line(plotted, "#165440", 2.2, false);
  ctx.fillStyle = "#165440";
  for (const [age, value] of plotted) {
    ctx.beginPath();
    ctx.arc(x(age), y(value), 3.8, 0, 2 * Math.PI);
    ctx.fill();
  }
}
