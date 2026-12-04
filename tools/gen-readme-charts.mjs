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
  green: { dark: ["#34d399", "#16a34a"], light: ["#22c55e", "#15803d"] },
  lime: { dark: ["#a3e635", "#65a30d"], light: ["#84cc16", "#4d7c0f"] },
  yellow: { dark: ["#facc15", "#ca8a04"], light: ["#eab308", "#a16207"] },
  orange: { dark: ["#fb923c", "#ea580c"], light: ["#f97316", "#c2410c"] },
  red: { dark: ["#f87171", "#dc2626"], light: ["#ef4444", "#b91c1c"] },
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
    refLine: "#58a6ff",
    refText: "#79c0ff",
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
    refLine: "#0969da",
    refText: "#0969da",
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
      { label: "gopurs", value: 22.34, color: "green", bold: true },
      { label: "C -O3", value: 23.33, color: "green", bold: false },
      { label: "googoo", value: 30.47, color: "lime", bold: false },
      { label: "JS FFI", value: 62.86, color: "yellow", bold: false },
      { label: "backend-es", value: 166.18, color: "orange", bold: false },
      { label: "purs JS", value: 250.63, color: "red", bold: false },
    ],
  },
  {
    id: "bench-runtime-ratio-c",
    ariaLabel: "Runtime comparison ratio vs C (-O3): gopurs vs C, googoo, and JavaScript (lower is better)",
    unit: "x",
    title: "Ratio /C",
    refValue: 1,
    refLabel: "1× C",
    maxVal: 14,
    ticks: [0, 2, 4, 6, 8, 10, 12, 14],
    rows: [
      { label: "gopurs", value: 0.96, display: "0.96x", color: "green", bold: true },
      { label: "C -O3", value: 1.0, display: "1.00x", color: "green", bold: false },
      { label: "JS FFI", value: 2.69, display: "2.69x", color: "lime", bold: false },
      { label: "googoo (103/106)", value: 5.02, display: "5.02x", color: "yellow", bold: false },
      { label: "backend-es", value: 7.12, display: "7.12x", color: "orange", bold: false },
      { label: "purs JS", value: 10.74, display: "10.74x", color: "red", bold: false },
    ],
  },
  {
    id: "bench-runtime-ratio-js",
    ariaLabel: "Runtime comparison ratio vs purs JS: gopurs vs C, googoo, and JavaScript (lower is better)",
    unit: "x",
    title: "Ratio /JS",
    refValue: 1,
    refLabel: "1× JS",
    maxVal: 1.2,
    ticks: [0, 0.2, 0.4, 0.6, 0.8, 1, 1.2],
    rows: [
      { label: "gopurs", value: 0.089, display: "0.089x", color: "green", bold: true },
      { label: "C -O3", value: 0.093, display: "0.093x", color: "green", bold: false },
      { label: "googoo (103/106)", value: 0.21, display: "0.21x", color: "lime", bold: false },
      { label: "JS FFI", value: 0.25, display: "0.25x", color: "yellow", bold: false },
      { label: "backend-es", value: 0.66, display: "0.66x", color: "orange", bold: false },
      { label: "purs JS", value: 1.0, display: "1.00x", color: "red", bold: false },
    ],
  },
  {
    id: "bench-b8x",
    ariaLabel: "End-to-end b8x compilation: iris + gopurs vs purs JS (lower is better)",
    unit: "s",
    maxVal: 100,
    ticks: [0, 20, 40, 60, 80, 100],
    rows: [
      { label: "iris + gopurs --dev", value: 24.53, color: "green", bold: true },
      { label: "iris + gopurs", value: 39.28, color: "lime", bold: false },
      { label: "purs", value: 48.21, color: "yellow", bold: false },
      { label: "purs + gopurs --dev", value: 70.29, color: "orange", bold: false },
      { label: "purs + gopurs", value: 87.29, color: "red", bold: false },
    ],
  },
  {
    id: "bench-b8x-ratio-js",
    ariaLabel: "End-to-end b8x compilation ratio vs purs JS: iris + gopurs vs purs JS (lower is better)",
    unit: "x",
    title: "Ratio /JS",
    refValue: 1,
    refLabel: "1× JS",
    maxVal: 2.5,
    ticks: [0, 0.5, 1, 1.5, 2, 2.5],
    rows: [
      { label: "iris + gopurs --dev", value: 0.51, display: "0.51x", color: "green", bold: true },
      { label: "iris + gopurs", value: 0.81, display: "0.81x", color: "lime", bold: false },
      { label: "purs", value: 1.0, display: "1.00x", color: "yellow", bold: false },
      { label: "purs + gopurs --dev", value: 1.46, display: "1.46x", color: "orange", bold: false },
      { label: "purs + gopurs", value: 1.81, display: "1.81x", color: "red", bold: false },
    ],
  },
  {
    id: "bench-googoo",
    ariaLabel: "Go backend compilation: googoo vs gopurs (lower is better)",
    unit: "s",
    maxVal: 8,
    ticks: [0, 2, 4, 6, 8],
    rows: [
      { label: "googoo", value: 4.73, color: "green", bold: false },
      { label: "gopurs --dev", value: 4.8, color: "green", bold: true },
      { label: "gopurs", value: 6.25, color: "lime", bold: false },
    ],
  },
  {
    id: "bench-googoo-ratio-googoo",
    ariaLabel: "Go backend compilation ratio vs googoo: googoo vs gopurs (lower is better)",
    unit: "x",
    title: "Ratio /googoo",
    refValue: 1,
    refLabel: "1× googoo",
    maxVal: 1.5,
    ticks: [0, 0.25, 0.5, 0.75, 1, 1.25, 1.5],
    rows: [
      { label: "googoo", value: 1.0, display: "1.00x", color: "green", bold: false },
      { label: "gopurs --dev", value: 1.02, display: "1.02x", color: "green", bold: true },
      { label: "gopurs", value: 1.32, display: "1.32x", color: "lime", bold: false },
    ],
  },
];

const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

function renderSvg(chart, mode) {
  const th = THEMES[mode];
  const isRatio = chart.unit === "x";
  const width = 860;
  const padTop = chart.title ? 36 : 24;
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
      `    </linearGradient>`,
    );
  }

  const unitSuffix = isRatio ? "x" : ` ${chart.unit}`;
  const gridLines = [];
  for (let idx = 0; idx < chart.ticks.length; idx++) {
    const tick = chart.ticks[idx];
    const isLast = idx === chart.ticks.length - 1;
    const x = plotLeft + (tick / chart.maxVal) * plotWidth;
    const anchor = isLast && tick === chart.maxVal ? "end" : "middle";
    const tickLabel = `${tick}${isLast ? unitSuffix : ""}`;
    gridLines.push(
      `  <line x1="${x.toFixed(1)}" y1="${padTop - 4}" x2="${x.toFixed(1)}" y2="${axisY}" stroke="${th.grid}" stroke-width="1"${tick > 0 ? ' stroke-dasharray="3 4"' : ""}/>`,
      `  <text x="${x.toFixed(1)}" y="${axisY + 18}" text-anchor="${anchor}" font-family="${font}" font-size="11.5" fill="${th.axisText}">${tickLabel}</text>`,
    );
  }

  const headerAndRef = [];
  if (chart.title) {
    headerAndRef.push(
      `  <text x="${plotLeft - 14}" y="22" text-anchor="end" font-family="${font}" font-size="12" font-weight="600" fill="${th.labelBold}">${esc(chart.title)}</text>`,
    );
  }

  const refOverlay = [];
  if (chart.refValue != null && chart.refLabel) {
    const refRelX = (chart.refValue / chart.maxVal) * plotWidth;
    if (refRelX >= 12 && refRelX <= plotWidth + 0.5) {
      const refX = plotLeft + refRelX;
      const refAnchor = refRelX < 24 ? "start" : refRelX > plotWidth - 36 ? "end" : "middle";
      refOverlay.push(
        `  <line x1="${refX.toFixed(1)}" y1="${padTop - 6}" x2="${refX.toFixed(1)}" y2="${axisY}" stroke="${th.refLine}" stroke-opacity="0.55" stroke-width="1.5" stroke-dasharray="4 3"/>`,
        `  <text x="${refX.toFixed(1)}" y="22" text-anchor="${refAnchor}" font-family="${font}" font-size="11.5" font-weight="600" fill="${th.refText}">${esc(chart.refLabel)}</text>`,
      );
    }
  }

  const firstBoldIdx = chart.rows.findIndex((r) => r.bold);
  const tracks = [];
  const bars = [];
  chart.rows.forEach((row, i) => {
    const isBold = i === firstBoldIdx;
    const rowTop = padTop + i * rowPitch;
    const barY = rowTop + (rowPitch - barHeight) / 2;
    const textY = barY + barHeight / 2 + 4.5;
    const rawW = (row.value / chart.maxVal) * plotWidth;
    const barW = Math.max(rawW, 8);
    const valX = plotLeft + barW + 10;
    const valStr = row.display || `${row.value.toFixed(2)} ${chart.unit}`;

    const labelEl = `  <text x="${plotLeft - 14}" y="${textY.toFixed(1)}" text-anchor="end" font-family="${font}" font-size="13" font-weight="${isBold ? "600" : "400"}" fill="${isBold ? th.labelBold : th.label}">${esc(row.label)}</text>`;
    const trackEl = `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${plotWidth}" height="${barHeight}" rx="6" fill="${th.track}"/>`;
    const fillEl = `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${barW.toFixed(1)}" height="${barHeight}" rx="6" fill="url(#grad-${row.color})"/>`;
    const valEl = `  <text x="${valX.toFixed(1)}" y="${textY.toFixed(1)}" text-anchor="start" font-family="${mono}" font-size="12.5" font-weight="${isBold ? "600" : "500"}" fill="${isBold ? th.value : th.valueMuted}">${esc(valStr)}</text>`;

    if (refOverlay.length > 0) {
      tracks.push(trackEl);
      bars.push(labelEl, fillEl, valEl);
    } else {
      bars.push(labelEl, trackEl, fillEl, valEl);
    }
  });

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(chart.ariaLabel)}">`,
    `  <defs>`,
    ...defs,
    `  </defs>`,
    `  <rect x="0.5" y="0.5" width="${width - 1}" height="${height - 1}" rx="12" fill="${th.bg}" stroke="${th.border}"/>`,
    ...gridLines,
    ...headerAndRef,
    ...tracks,
    ...refOverlay,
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
