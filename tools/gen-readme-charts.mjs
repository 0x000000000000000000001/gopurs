#!/usr/bin/env node
// Generate dark and light SVG bar charts for gopurs README.md.
// All numbers come from the official altbak.pub benchmark baselines.
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../", import.meta.url));
const OUT_DIR = join(ROOT, "docs/assets");
mkdirSync(OUT_DIR, { recursive: true });

// Color stops (from fast green -> lime -> yellow -> orange -> slow red)
const PALETTE = {
  green:  { dark: ["#34d399", "#16a34a"], light: ["#22c55e", "#15803d"] },
  lime:   { dark: ["#a3e635", "#65a30d"], light: ["#84cc16", "#4d7c0f"] },
  yellow: { dark: ["#facc15", "#ca8a04"], light: ["#eab308", "#a16207"] },
  orange: { dark: ["#fb923c", "#ea580c"], light: ["#f97316", "#c2410c"] },
  red:    { dark: ["#f87171", "#dc2626"], light: ["#ef4444", "#b91c1c"] },
};

const THEMES = {
  dark: {
    bg: "#0d1117",
    border: "#30363d",
    track: "#161b22",
    grid: "#21262d",
    axisText: "#8b949e",
    label: "#c9d1d9",
    labelBold: "#f0f6fc",
    value: "#f0f6fc",
    valueMuted: "#b1bac4",
  },
  light: {
    bg: "#ffffff",
    border: "#d0d7de",
    track: "#f3f4f6",
    grid: "#e5e9ef",
    axisText: "#656d76",
    label: "#424a53",
    labelBold: "#1f2328",
    value: "#1f2328",
    valueMuted: "#424a53",
  },
};

const CHARTS = [
  {
    id: "bench-runtime",
    ariaLabel: "Runtime comparison: gopurs vs C, googoo, and JavaScript (lower is better)",
    unit: "ms",
    maxVal: 300,
    ticks: [0, 50, 100, 150, 200, 250, 300],
    rows: [
      { label: "gopurs",     value: 22.34,  color: "green",  bold: true },
      { label: "C -O3",      value: 23.33,  color: "green",  bold: false },
      { label: "googoo",     value: 30.47,  color: "lime",   bold: false },
      { label: "JS FFI",     value: 62.86,  color: "yellow", bold: false },
      { label: "backend-es", value: 166.18, color: "orange", bold: false },
      { label: "purs JS",    value: 250.63, color: "red",    bold: false },
    ],
  },
  {
    id: "bench-b8x",
    ariaLabel: "End-to-end b8x compilation: iris + gopurs vs purs JS (lower is better)",
    unit: "s",
    maxVal: 120,
    ticks: [0, 20, 40, 60, 80, 100, 120],
    rows: [
      { label: "iris + gopurs --dev", value: 26.14, color: "green",  bold: true },
      { label: "purs",                value: 45.91, color: "lime",   bold: false },
      { label: "iris + gopurs",       value: 53.75, color: "yellow", bold: false },
      { label: "purs + gopurs --dev", value: 69.93, color: "orange", bold: false },
      { label: "purs + gopurs",       value: 97.42, color: "red",    bold: false },
    ],
  },
  {
    id: "bench-googoo",
    ariaLabel: "Go backend compilation: googoo vs gopurs (lower is better)",
    unit: "s",
    maxVal: 8,
    ticks: [0, 2, 4, 6, 8],
    rows: [
      { label: "googoo",       value: 4.59, color: "green",  bold: false },
      { label: "gopurs --dev", value: 4.85, color: "green",  bold: true },
      { label: "gopurs",       value: 6.19, color: "yellow", bold: false },
    ],
  },
];

const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

function renderSvg(chart, mode) {
  const th = THEMES[mode];
  const width = 860;
  const padTop = 24;
  const padBottom = 38;
  const rowPitch = 40;
  const barHeight = 24;
  const plotLeft = 176;
  const plotWidth = 656;
  const rowsHeight = chart.rows.length * rowPitch;
  const height = padTop + rowsHeight + padBottom;
  const axisY = padTop + rowsHeight + 4;

  const font = `-apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif`;
  const mono = `ui-monospace, SFMono-Regular, SF Mono, Menlo, Consolas, monospace`;

  const defs = [];
  const usedColors = [...new Set(chart.rows.map((r) => r.color))];
  for (const c of usedColors) {
    const [c0, c1] = PALETTE[c][mode];
    defs.push(
      `    <linearGradient id="grad-${c}" x1="0%" y1="0%" x2="100%" y2="0%">`,
      `      <stop offset="0%" stop-color="${c0}"/>`,
      `      <stop offset="100%" stop-color="${c1}"/>`,
      `    </linearGradient>`
    );
  }

  const gridLines = [];
  for (let idx = 0; idx < chart.ticks.length; idx++) {
    const tick = chart.ticks[idx];
    const isLast = idx === chart.ticks.length - 1;
    const x = plotLeft + (tick / chart.maxVal) * plotWidth;
    const anchor = isLast && tick === chart.maxVal ? "end" : "middle";
    const tickLabel = `${tick}${isLast ? " " + chart.unit : ""}`;
    gridLines.push(
      `  <line x1="${x.toFixed(1)}" y1="${padTop - 4}" x2="${x.toFixed(1)}" y2="${axisY}" stroke="${th.grid}" stroke-width="1"${tick > 0 ? ' stroke-dasharray="3 4"' : ""}/>`,
      `  <text x="${x.toFixed(1)}" y="${axisY + 18}" text-anchor="${anchor}" font-family="${font}" font-size="11.5" fill="${th.axisText}">${tickLabel}</text>`
    );
  }

  const firstBoldIdx = chart.rows.findIndex((r) => r.bold);
  const bars = [];
  chart.rows.forEach((row, i) => {
    const isBold = i === firstBoldIdx;
    const rowTop = padTop + i * rowPitch;
    const barY = rowTop + (rowPitch - barHeight) / 2;
    const textY = barY + barHeight / 2 + 4.5;
    const rawW = (row.value / chart.maxVal) * plotWidth;
    const barW = Math.max(rawW, 8);
    const valX = plotLeft + barW + 10;
    const valStr = `${row.value.toFixed(2)} ${chart.unit}`;

    bars.push(
      `  <text x="${plotLeft - 14}" y="${textY.toFixed(1)}" text-anchor="end" font-family="${font}" font-size="13" font-weight="${isBold ? "600" : "400"}" fill="${isBold ? th.labelBold : th.label}">${esc(row.label)}</text>`,
      `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${plotWidth}" height="${barHeight}" rx="6" fill="${th.track}"/>`,
      `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${barW.toFixed(1)}" height="${barHeight}" rx="6" fill="url(#grad-${row.color})"/>`,
      `  <text x="${valX.toFixed(1)}" y="${textY.toFixed(1)}" text-anchor="start" font-family="${mono}" font-size="12.5" font-weight="${isBold ? "600" : "500"}" fill="${isBold ? th.value : th.valueMuted}">${esc(valStr)}</text>`
    );
  });

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(chart.ariaLabel)}">`,
    `  <defs>`,
    ...defs,
    `  </defs>`,
    `  <rect x="0.5" y="0.5" width="${width - 1}" height="${height - 1}" rx="12" fill="${th.bg}" stroke="${th.border}"/>`,
    ...gridLines,
    ...bars,
    `</svg>`,
    "",
  ].join("\n");
}

for (const chart of CHARTS) {
  for (const mode of ["dark", "light"]) {
    const outPath = join(OUT_DIR, `${chart.id}-${mode}.svg`);
    writeFileSync(outPath, renderSvg(chart, mode));
  }
}
console.log(`Generated ${CHARTS.length * 2} SVGs in ${OUT_DIR}`);
