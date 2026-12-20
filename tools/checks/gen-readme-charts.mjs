#!/usr/bin/env node
// Generate dark Neon DSO SVG bar charts for gopurs README.md.
// All numbers come from the official altbak.pub benchmark baselines.
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../../", import.meta.url));
const README_PATH = join(ROOT, "README.md");
const OUT_DIR = join(ROOT, "docs/assets");
const checkOnly = process.argv.includes("--check");
if (!checkOnly) mkdirSync(OUT_DIR, { recursive: true });

// Neon DSO phosphor palette (fast green -> lime -> yellow -> orange -> slow red)
const NEON_PALETTE = {
  green: {
    stroke0: "#28CA90",
    stroke1: "#63F5BF",
    fill0: "#14523E",
    fill1: "#30D99B",
    glow: "#3AE8A7",
    text: "#73F7C4",
  },
  lime: {
    stroke0: "#82CE26",
    stroke1: "#BFF74A",
    fill0: "#2E4A11",
    fill1: "#90DF2E",
    glow: "#A3E635",
    text: "#C8F57A",
  },
  yellow: {
    stroke0: "#DFAD12",
    stroke1: "#FDE047",
    fill0: "#4F390B",
    fill1: "#EAB308",
    glow: "#FACC15",
    text: "#FDE68A",
  },
  orange: {
    stroke0: "#E87622",
    stroke1: "#FCAF5B",
    fill0: "#54260D",
    fill1: "#F2802E",
    glow: "#FB923C",
    text: "#FDBA74",
  },
  red: { stroke0: "#E44B4B", stroke1: "#FF8080", fill0: "#56181E", fill1: "#F04B4B", glow: "#F87171", text: "#FCA5A5" },
};

const DSO_THEME = {
  bgCenter: "#0E1822",
  bgEdge: "#080D13",
  border: "#1E3245",
  innerBorder: "#2D4A64",
  bracket: "#3F6485",
  subGrid: "#0F1C28",
  gridMajor: "#1B2F42",
  gridHoriz: "#132231",
  crosshair: "#2D4A64",
  axisLine: "#2C4862",
  tickMajor: "#4D7396",
  tickMinor: "#284158",
  trackFill: "#0A121B",
  trackStroke: "#172838",
  axisText: "#7B9AB6",
  captionText: "#6E8DA8",
  label: "#C4D5E5",
  labelBold: "#F3F9FF",
  valueMuted: "#BACDE0",
  refLine: "#E6F6FF",
  refGlow: "#38BDF8",
  refBadgeBg: "#0B1D2C",
  refBadgeStroke: "#52C7FA",
  refText: "#E8F8FF",
  fillOp0: "0.28",
  fillOp1: "0.46",
  fillOp0Bold: "0.35",
  fillOp1Bold: "0.56",
  glowOp: "0.58",
  glowOpBold: "0.80",
  sheenOp: "0.20",
  valBackdrop: "#0A121B",
};

const CHARTS = [
  {
    id: "bench-runtime",
    ariaLabel: "Runtime comparison: gopurs vs C, googoo, and JavaScript (lower is better)",
    unit: "ms",
    maxVal: 350,
    ticks: [0, 50, 100, 150, 200, 250, 300, 350],
    rows: [
      { label: "gopurs", value: 23.24, bold: true },
      { label: "C -O3", value: 25.03, bold: false },
      { label: "googoo (143/151)", value: 37.97, bold: false },
      { label: "JS FFI (106/151)", value: 62.86, bold: false },
      { label: "backend-es (106/151)", value: 166.18, bold: false },
      { label: "purs JS", value: 340.71, bold: false },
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
      { label: "gopurs", value: 0.93, display: "0.93x", bold: true },
      { label: "C -O3", value: 1.0, display: "1.00x", bold: false },
      { label: "JS FFI (106/151)", value: 2.69, display: "2.69x", bold: false },
      { label: "googoo (143/151)", value: 5.11, display: "5.11x", bold: false },
      { label: "backend-es (106/151)", value: 7.12, display: "7.12x", bold: false },
      { label: "purs JS", value: 13.61, display: "13.61x", bold: false },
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
      { label: "gopurs", value: 0.068, display: "0.068x", bold: true },
      { label: "C -O3", value: 0.073, display: "0.073x", bold: false },
      { label: "googoo (143/151)", value: 0.18, display: "0.18x", bold: false },
      { label: "JS FFI (106/151)", value: 0.25, display: "0.25x", bold: false },
      { label: "backend-es (106/151)", value: 0.66, display: "0.66x", bold: false },
      { label: "purs JS", value: 1.0, display: "1.00x", bold: false },
    ],
  },
  {
    id: "bench-b8x",
    ariaLabel: "End-to-end b8x compilation: PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)",
    unit: "s",
    maxVal: 60,
    ticks: [0, 10, 20, 30, 40, 50, 60],
    caption: "2,711 mod. · cold + 3 inc",
    plotLeft: 200,
    rows: [
      { label: "PS → IR, mu", value: 2.68, bold: false },
      { label: "PS → Go, gopurs --dev", value: 7.67, bold: true },
      { label: "PS → JS, iris", value: 9.79, bold: false },
      { label: "PS → Go, gopurs", value: 17.62, bold: true },
      { label: "PS → JS, purs", value: 48.21, bold: false },
    ],
  },
  {
    id: "bench-b8x-ratio-js",
    ariaLabel:
      "End-to-end b8x compilation ratio vs purs JS: PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)",
    unit: "x",
    title: "Ratio /JS",
    refValue: 1,
    refLabel: "1× JS",
    maxVal: 1.2,
    ticks: [0, 0.2, 0.4, 0.6, 0.8, 1, 1.2],
    caption: "2,711 mod. · cold + 3 inc",
    plotLeft: 200,
    rows: [
      { label: "PS → IR, mu", value: 0.06, display: "0.06x", bold: false },
      { label: "PS → Go, gopurs --dev", value: 0.16, display: "0.16x", bold: true },
      { label: "PS → JS, iris", value: 0.2, display: "0.20x", bold: false },
      { label: "PS → Go, gopurs", value: 0.37, display: "0.37x", bold: true },
      { label: "PS → JS, purs", value: 1.0, display: "1.00x", bold: false },
    ],
  },
  {
    id: "bench-b8x-inc",
    ariaLabel:
      "Incremental b8x compilation (combined total of 3 single-file edits across 2,711 modules): PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)",
    unit: "s",
    title: "Incremental (sum of 3)",
    caption: "2,711 mod. · 3 inc total",
    maxVal: 30,
    ticks: [0, 5, 10, 15, 20, 25, 30],
    plotLeft: 200,
    rows: [
      { label: "PS → IR, mu", value: 0.35, bold: false },
      { label: "PS → Go, gopurs --dev", value: 1.71, bold: true },
      { label: "PS → Go, gopurs", value: 3.42, bold: true },
      { label: "PS → JS, iris", value: 7.07, bold: false },
      { label: "PS → JS, purs", value: 22.29, bold: false },
    ],
  },
  {
    id: "bench-b8x-inc-ratio-js",
    ariaLabel:
      "Incremental b8x compilation ratio vs purs JS (combined total of 3 single-file edits across 2,711 modules): PS to IR (mu), Go (gopurs), and JS (iris, purs) (lower is better)",
    unit: "x",
    title: "Ratio /JS",
    caption: "2,711 mod. · 3 inc total",
    refValue: 1,
    refLabel: "1× JS",
    maxVal: 1.2,
    ticks: [0, 0.2, 0.4, 0.6, 0.8, 1, 1.2],
    plotLeft: 200,
    rows: [
      { label: "PS → IR, mu", value: 0.016, display: "0.016x", bold: false },
      { label: "PS → Go, gopurs --dev", value: 0.077, display: "0.077x", bold: true },
      { label: "PS → Go, gopurs", value: 0.15, display: "0.15x", bold: true },
      { label: "PS → JS, iris", value: 0.32, display: "0.32x", bold: false },
      { label: "PS → JS, purs", value: 1.0, display: "1.00x", bold: false },
    ],
  },
  {
    id: "bench-googoo",
    ariaLabel: "Go backend compilation: googoo vs gopurs (lower is better)",
    unit: "s",
    maxVal: 6,
    ticks: [0, 1, 2, 3, 4, 5, 6],
    rows: [
      { label: "gopurs --dev", value: 3.74, bold: true },
      { label: "gopurs", value: 4.79, bold: false },
      { label: "googoo", value: 5.12, bold: false },
    ],
  },
  {
    id: "bench-googoo-ratio-googoo",
    ariaLabel: "Go backend compilation ratio vs googoo: googoo vs gopurs (lower is better)",
    unit: "x",
    title: "Ratio /googoo",
    refValue: 1,
    refLabel: "1× googoo",
    maxVal: 1.25,
    ticks: [0, 0.25, 0.5, 0.75, 1, 1.25],
    rows: [
      { label: "gopurs --dev", value: 0.73, display: "0.73x", bold: true },
      { label: "gopurs", value: 0.94, display: "0.94x", bold: false },
      { label: "googoo", value: 1.0, display: "1.00x", bold: false },
    ],
  },
];

const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

function assignColor(v, minVal, maxVal, isLog = false) {
  if (maxVal <= minVal || maxVal <= 0) return "green";
  const span = (maxVal - minVal) / maxVal;
  const t =
    isLog && minVal > 0 && v > 0
      ? ((Math.log10(v) - Math.log10(minVal)) / (Math.log10(maxVal) - Math.log10(minVal))) * span
      : (v - minVal) / maxVal;
  if (t < 0.2) return "green";
  if (t < 0.4) return "lime";
  if (t < 0.6) return "yellow";
  if (t < 0.8) return "orange";
  return "red";
}

function buildLinearMinorTicks(ticks, maxVal, plotWidth) {
  const minors = [];
  for (let i = 0; i < ticks.length - 1; i++) {
    const t0 = ticks[i];
    const t1 = ticks[i + 1];
    const x0 = (t0 / maxVal) * plotWidth;
    const x1 = (t1 / maxVal) * plotWidth;
    const spanPx = x1 - x0;
    if (spanPx < 24) continue;
    const step = t1 - t0;
    const firstDigit = Number(step.toExponential()[0]);
    const divs = spanPx < 52 ? 2 : firstDigit === 2 || firstDigit === 4 || firstDigit === 8 ? 4 : 5;
    for (let k = 1; k < divs; k++) {
      minors.push({ x: x0 + (spanPx * k) / divs, mid: divs % 2 === 0 && k === divs / 2 });
    }
  }
  return minors;
}

function renderSvg(chart) {
  const th = DSO_THEME;
  const isRatio = chart.unit === "x";
  const minVal = Math.min(...chart.rows.map((r) => r.value));
  const maxVal = Math.max(...chart.rows.map((r) => r.value));
  const coloredRows = chart.rows.map((r) => ({
    ...r,
    color: assignColor(r.value, minVal, maxVal, Boolean(chart.isLog)),
  }));
  const width = 860;
  const padTop = chart.title ? 40 : 24;
  const padBottom = 42;
  const rowPitch = 40;
  const barHeight = 24;
  const plotLeft = chart.plotLeft ?? 176;
  const plotWidth = width - plotLeft - 28;
  const plotRight = plotLeft + plotWidth;
  const rowsHeight = coloredRows.length * rowPitch;
  const height = padTop + rowsHeight + padBottom;
  const axisY = padTop + rowsHeight + 6;
  const gridTop = padTop - 4;

  const font = `-apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif`;
  const mono = `ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Consolas, monospace`;

  const defs = [
    `    <radialGradient id="dso-bg" cx="55%" cy="45%" r="72%">`,
    `      <stop offset="0%" stop-color="${th.bgCenter}"/>`,
    `      <stop offset="100%" stop-color="${th.bgEdge}"/>`,
    `    </radialGradient>`,
    `    <clipPath id="panel-clip">`,
    `      <rect x="1" y="1" width="${width - 2}" height="${height - 2}" rx="11.5"/>`,
    `    </clipPath>`,
    `    <pattern id="dso-subgrid" x="${plotLeft}" y="${padTop}" width="${rowPitch}" height="${rowPitch}" patternUnits="userSpaceOnUse">`,
    `      <path d="M ${rowPitch} 0 L 0 0 0 ${rowPitch}" fill="none" stroke="${th.subGrid}" stroke-width="0.75"/>`,
    `    </pattern>`,
    `    <filter id="neon-glow" filterUnits="userSpaceOnUse" x="0" y="0" width="${width}" height="${height}">`,
    `      <feGaussianBlur stdDeviation="3.4"/>`,
    `    </filter>`,
    `    <filter id="neon-glow-strong" filterUnits="userSpaceOnUse" x="0" y="0" width="${width}" height="${height}">`,
    `      <feGaussianBlur stdDeviation="4.6"/>`,
    `    </filter>`,
    `    <filter id="ref-glow" filterUnits="userSpaceOnUse" x="0" y="0" width="${width}" height="${height}">`,
    `      <feGaussianBlur stdDeviation="2.4"/>`,
    `    </filter>`,
  ];
  const usedColors = [...new Set(coloredRows.map((r) => r.color))];
  for (const c of usedColors) {
    const p = NEON_PALETTE[c];
    defs.push(
      `    <linearGradient id="fill-${c}" x1="0%" y1="0%" x2="100%" y2="0%">`,
      `      <stop offset="0%" stop-color="${p.fill0}" stop-opacity="${th.fillOp0}"/>`,
      `      <stop offset="100%" stop-color="${p.fill1}" stop-opacity="${th.fillOp1}"/>`,
      `    </linearGradient>`,
      `    <linearGradient id="fill-${c}-bold" x1="0%" y1="0%" x2="100%" y2="0%">`,
      `      <stop offset="0%" stop-color="${p.fill0}" stop-opacity="${th.fillOp0Bold}"/>`,
      `      <stop offset="100%" stop-color="${p.fill1}" stop-opacity="${th.fillOp1Bold}"/>`,
      `    </linearGradient>`,
      `    <linearGradient id="stroke-${c}" x1="0%" y1="0%" x2="100%" y2="0%">`,
      `      <stop offset="0%" stop-color="${p.stroke0}"/>`,
      `      <stop offset="100%" stop-color="${p.stroke1}"/>`,
      `    </linearGradient>`,
    );
  }

  const bOff = 9;
  const bLen = 10;
  const brackets = [
    `M ${bOff} ${bOff + bLen} V ${bOff} H ${bOff + bLen}`,
    `M ${width - bOff - bLen} ${bOff} H ${width - bOff} V ${bOff + bLen}`,
    `M ${bOff} ${height - bOff - bLen} V ${height - bOff} H ${bOff + bLen}`,
    `M ${width - bOff - bLen} ${height - bOff} H ${width - bOff} V ${height - bOff - bLen}`,
  ].join(" ");

  const graticule = [
    `  <rect x="1" y="1" width="${width - 2}" height="${height - 2}" fill="url(#dso-subgrid)" clip-path="url(#panel-clip)"/>`,
  ];
  for (let i = 1; i < coloredRows.length; i++) {
    const y = padTop + i * rowPitch;
    graticule.push(
      `  <line x1="20" y1="${y.toFixed(1)}" x2="${plotRight}" y2="${y.toFixed(1)}" stroke="${th.gridHoriz}" stroke-width="0.9"/>`,
    );
  }

  const unitSuffix = isRatio ? "x" : ` ${chart.unit}`;
  const axisElements = [];
  let firstTickLabel = "";
  for (let idx = 0; idx < chart.ticks.length; idx++) {
    const tick = chart.ticks[idx];
    const isFirst = idx === 0;
    const isLast = idx === chart.ticks.length - 1;
    const x = plotLeft + (tick / chart.maxVal) * plotWidth;
    const anchor = isLast && tick === chart.maxVal ? "end" : "middle";
    const tickLabel = `${tick}${isLast ? unitSuffix : ""}`;
    if (isFirst) firstTickLabel = tickLabel;

    if (isFirst) {
      graticule.push(
        `  <line x1="${x.toFixed(1)}" y1="${gridTop}" x2="${x.toFixed(1)}" y2="${axisY}" stroke="${th.axisLine}" stroke-width="1.2"/>`,
      );
    } else {
      graticule.push(
        `  <line x1="${x.toFixed(1)}" y1="${gridTop}" x2="${x.toFixed(1)}" y2="${axisY}" stroke="${th.gridMajor}" stroke-width="0.95"/>`,
      );
      for (let r = 1; r < coloredRows.length; r++) {
        const cy = padTop + r * rowPitch;
        graticule.push(
          `  <path d="M ${(x - 2.5).toFixed(1)} ${cy.toFixed(1)} H ${(x + 2.5).toFixed(1)} M ${x.toFixed(1)} ${(cy - 2.5).toFixed(1)} V ${(cy + 2.5).toFixed(1)}" stroke="${th.crosshair}" stroke-width="0.9"/>`,
        );
      }
    }

    axisElements.push(
      `  <line x1="${x.toFixed(1)}" y1="${(axisY - 4.5).toFixed(1)}" x2="${x.toFixed(1)}" y2="${(axisY + 4.5).toFixed(1)}" stroke="${th.tickMajor}" stroke-width="1.15"/>`,
      `  <text x="${x.toFixed(1)}" y="${axisY + 19}" text-anchor="${anchor}" font-family="${mono}" font-size="11" fill="${th.axisText}">${tickLabel}</text>`,
    );
  }

  axisElements.push(
    `  <line x1="${plotLeft}" y1="${axisY}" x2="${plotRight}" y2="${axisY}" stroke="${th.axisLine}" stroke-width="1"/>`,
  );
  for (const mt of buildLinearMinorTicks(chart.ticks, chart.maxVal, plotWidth)) {
    const mx = plotLeft + mt.x;
    const tickH = mt.mid ? 4.5 : 2.8;
    axisElements.push(
      `  <line x1="${mx.toFixed(1)}" y1="${(axisY - tickH).toFixed(1)}" x2="${mx.toFixed(1)}" y2="${(axisY + (mt.mid ? 2.5 : 1.5)).toFixed(1)}" stroke="${th.tickMinor}" stroke-width="${mt.mid ? "1" : "0.8"}"/>`,
    );
  }
  for (let i = 0; i < coloredRows.length; i++) {
    const cy = padTop + i * rowPitch + rowPitch / 2;
    axisElements.push(
      `  <line x1="${plotLeft - 5}" y1="${cy.toFixed(1)}" x2="${plotLeft}" y2="${cy.toFixed(1)}" stroke="${th.tickMajor}" stroke-width="1"/>`,
    );
  }

  if (chart.caption) {
    const firstTickHalfW = firstTickLabel.length * 3.4;
    const captionX = plotLeft - Math.max(16, Math.ceil(firstTickHalfW + 11));
    axisElements.push(
      `  <text x="${captionX}" y="${axisY + 19}" text-anchor="end" font-family="${mono}" font-size="10" fill="${th.captionText}">${esc(chart.caption)}</text>`,
    );
  }

  const headerElements = [];
  if (chart.title) {
    headerElements.push(
      `  <text x="${plotLeft - 14}" y="24" text-anchor="end" font-family="${font}" font-size="12" font-weight="600" letter-spacing="0.02em" fill="${th.labelBold}">${esc(chart.title)}</text>`,
    );
  }

  const refOverlay = [];
  let refX = null;
  if (chart.refValue != null && chart.refLabel) {
    const refRelX = (chart.refValue / chart.maxVal) * plotWidth;
    if (refRelX >= 12 && refRelX <= plotWidth + 0.5) {
      refX = plotLeft + refRelX;
      const badgeW = Math.ceil(chart.refLabel.length * 6.8 + 16);
      const badgeX = Math.max(plotLeft, Math.min(plotRight - badgeW, refX - badgeW / 2));
      const badgeCenterX = badgeX + badgeW / 2;
      const badgeTop = 9;
      const badgeH = 19;
      const refLineTop = badgeTop + badgeH + 2;
      refOverlay.push(
        `  <line x1="${refX.toFixed(1)}" y1="${refLineTop}" x2="${refX.toFixed(1)}" y2="${axisY}" stroke="${th.refGlow}" stroke-opacity="0.65" stroke-width="3" stroke-dasharray="5 3" filter="url(#ref-glow)"/>`,
        `  <line x1="${refX.toFixed(1)}" y1="${refLineTop}" x2="${refX.toFixed(1)}" y2="${axisY}" stroke="${th.refLine}" stroke-opacity="0.92" stroke-width="1.3" stroke-dasharray="5 3"/>`,
        `  <rect x="${badgeX.toFixed(1)}" y="${badgeTop}" width="${badgeW.toFixed(1)}" height="${badgeH}" rx="4" fill="${th.refBadgeBg}" stroke="${th.refBadgeStroke}" stroke-width="1"/>`,
        `  <text x="${badgeCenterX.toFixed(1)}" y="22" text-anchor="middle" font-family="${mono}" font-size="10.5" font-weight="600" fill="${th.refText}">${esc(chart.refLabel)}</text>`,
      );
    }
  }

  const firstBoldIdx = coloredRows.findIndex((r) => r.bold);
  const bars = [];
  const rowTexts = [];
  coloredRows.forEach((row, i) => {
    const p = NEON_PALETTE[row.color];
    const isBold = i === firstBoldIdx;
    const rowTop = padTop + i * rowPitch;
    const barY = rowTop + (rowPitch - barHeight) / 2;
    const textY = barY + barHeight / 2 + 4.3;
    const rawW = (row.value / chart.maxVal) * plotWidth;
    const barW = Math.max(rawW, 10);
    const valX = plotLeft + barW + 11;
    const valStr = row.display || `${row.value.toFixed(2)} ${chart.unit}`;

    bars.push(
      `  <rect x="${plotLeft}" y="${barY.toFixed(1)}" width="${plotWidth}" height="${barHeight}" rx="5" fill="${th.trackFill}" fill-opacity="0.65" stroke="${th.trackStroke}" stroke-width="0.75"/>`,
      `  <rect x="${(plotLeft + 0.8).toFixed(1)}" y="${(barY + 0.8).toFixed(1)}" width="${(barW - 1.6).toFixed(1)}" height="${(barHeight - 1.6).toFixed(1)}" rx="4.5" fill="none" stroke="${p.glow}" stroke-width="${isBold ? "3.4" : "2.5"}" stroke-opacity="${isBold ? th.glowOpBold : th.glowOp}" filter="url(#${isBold ? "neon-glow-strong" : "neon-glow"})"/>`,
      `  <rect x="${(plotLeft + 0.8).toFixed(1)}" y="${(barY + 0.8).toFixed(1)}" width="${(barW - 1.6).toFixed(1)}" height="${(barHeight - 1.6).toFixed(1)}" rx="4.5" fill="url(#fill-${row.color}${isBold ? "-bold" : ""})"/>`,
    );
    if (barW > 18) {
      bars.push(
        `  <line x1="${(plotLeft + 5).toFixed(1)}" y1="${(barY + 2.3).toFixed(1)}" x2="${(plotLeft + barW - 5).toFixed(1)}" y2="${(barY + 2.3).toFixed(1)}" stroke="${p.stroke1}" stroke-opacity="${th.sheenOp}" stroke-width="0.9" stroke-linecap="round"/>`,
      );
    }
    bars.push(
      `  <rect x="${(plotLeft + 0.8).toFixed(1)}" y="${(barY + 0.8).toFixed(1)}" width="${(barW - 1.6).toFixed(1)}" height="${(barHeight - 1.6).toFixed(1)}" rx="4.5" fill="none" stroke="url(#stroke-${row.color})" stroke-width="${isBold ? "1.75" : "1.5"}"/>`,
    );

    rowTexts.push(
      `  <text x="${plotLeft - 14}" y="${textY.toFixed(1)}" text-anchor="end" font-family="${font}" font-size="13" font-weight="${isBold ? "650" : "400"}" fill="${isBold ? th.labelBold : th.label}">${esc(row.label)}</text>`,
    );

    const valW = valStr.length * 7.6;
    if (refX !== null && refX >= valX - 5 && refX <= valX + valW + 5) {
      const bgX = valX - 4;
      const bgW = Math.min(plotRight - bgX, valW + 8);
      rowTexts.push(
        `  <rect x="${bgX.toFixed(1)}" y="${(barY + 2).toFixed(1)}" width="${bgW.toFixed(1)}" height="${barHeight - 4}" rx="3" fill="${th.valBackdrop}"/>`,
      );
    }
    rowTexts.push(
      `  <text x="${valX.toFixed(1)}" y="${textY.toFixed(1)}" text-anchor="start" font-family="${mono}" font-size="12.5" font-weight="${isBold ? "650" : "500"}" fill="${isBold ? p.text : th.valueMuted}">${esc(valStr)}</text>`,
    );
  });

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" role="img" aria-label="${esc(chart.ariaLabel)}">`,
    `  <defs>`,
    ...defs,
    `  </defs>`,
    `  <rect x="0.5" y="0.5" width="${width - 1}" height="${height - 1}" rx="12" fill="url(#dso-bg)" stroke="${th.border}" stroke-width="1"/>`,
    ...graticule,
    `  <rect x="1.5" y="1.5" width="${width - 3}" height="${height - 3}" rx="11" fill="none" stroke="${th.innerBorder}" stroke-opacity="0.35" stroke-width="0.75"/>`,
    `  <path d="${brackets}" fill="none" stroke="${th.bracket}" stroke-width="1.1" stroke-linecap="square"/>`,
    ...axisElements,
    ...headerElements,
    ...bars,
    ...refOverlay,
    ...rowTexts,
    `</svg>`,
    "",
  ].join("\n");
}

const EXTERNAL_URL = /^(?:[a-z][a-z0-9+.-]*:|\/\/)/i;

function stampSvgReferences(markdown, readmePath, renderedSvgs) {
  const baseDir = dirname(readmePath);
  const hashCache = new Map();

  const sha8For = (absPath) => {
    if (hashCache.has(absPath)) return hashCache.get(absPath);
    let data = renderedSvgs.get(absPath);
    if (data === undefined) {
      if (!existsSync(absPath)) return null;
      data = readFileSync(absPath);
    }
    const sha8 = createHash("sha256").update(data).digest("hex").slice(0, 8);
    hashCache.set(absPath, sha8);
    return sha8;
  };

  const stampUrl = (rawUrl) => {
    if (!rawUrl || EXTERNAL_URL.test(rawUrl)) return rawUrl;
    const hashIdx = rawUrl.indexOf("#");
    const beforeHash = hashIdx >= 0 ? rawUrl.slice(0, hashIdx) : rawUrl;
    const hashPart = hashIdx >= 0 ? rawUrl.slice(hashIdx) : "";
    const queryIdx = beforeHash.indexOf("?");
    const cleanPath = queryIdx >= 0 ? beforeHash.slice(0, queryIdx) : beforeHash;
    const queryPart = queryIdx >= 0 ? beforeHash.slice(queryIdx + 1) : "";
    if (!/\.svg$/i.test(cleanPath)) return rawUrl;
    let decodedPath;
    try {
      decodedPath = decodeURIComponent(cleanPath);
    } catch {
      return rawUrl;
    }
    const absPath = decodedPath.startsWith("/") ? join(ROOT, decodedPath.slice(1)) : resolve(baseDir, decodedPath);
    const sha8 = sha8For(absPath);
    if (!sha8) return rawUrl;
    const params = queryPart ? queryPart.split("&").filter((p) => p && !p.startsWith("v=")) : [];
    params.push(`v=${sha8}`);
    return `${cleanPath}?${params.join("&")}${hashPart}`;
  };

  const stampHtmlAttr = (tag, attrRe, isSrcset) =>
    tag.replace(attrRe, (full, prefix, quote, value) => {
      if (isSrcset) {
        const updated = value
          .split(",")
          .map((entry) =>
            entry.replace(/^(\s*)(\S+)([\s\S]*)$/, (_, lead, url, rest) => `${lead}${stampUrl(url)}${rest}`),
          )
          .join(",");
        return `${prefix}${quote}${updated}${quote}`;
      }
      return `${prefix}${quote}${stampUrl(value)}${quote}`;
    });

  const stampProse = (text) =>
    text
      .replace(/<source\b[^>]*>/gi, (tag) => stampHtmlAttr(tag, /(\bsrcset\s*=\s*)(["'])([^"']+)\2/gi, true))
      .replace(/<img\b[^>]*>/gi, (tag) => stampHtmlAttr(tag, /(\bsrc\s*=\s*)(["'])([^"']+)\2/gi, false))
      .replace(
        /(!\[[^\]]*\]\(\s*)(<)?([^)\s>]+)(>?)((?:\s+(?:"[^"]*"|'[^']*'))?\s*\))/g,
        (full, pre, open, url, close, post) => {
          const next = stampUrl(url);
          return next === url ? full : `${pre}${open || ""}${next}${close || ""}${post}`;
        },
      );

  const codePattern = /(^[ \t]*(`{3,}|~{3,})[^\n]*\n[\s\S]*?^[ \t]*\2[ \t]*(?:\n|$)|(`+)[^\n`]*?\3)/gm;
  let result = "";
  let lastIndex = 0;
  for (const match of markdown.matchAll(codePattern)) {
    result += stampProse(markdown.slice(lastIndex, match.index)) + match[0];
    lastIndex = match.index + match[0].length;
  }
  result += stampProse(markdown.slice(lastIndex));
  return result;
}

const renderedSvgs = new Map();
const staleSvgs = [];
for (const chart of CHARTS) {
  const fileName = `${chart.id}.svg`;
  const outPath = join(OUT_DIR, fileName);
  const rendered = renderSvg(chart);
  renderedSvgs.set(resolve(outPath), rendered);
  if (checkOnly) {
    const current = existsSync(outPath) ? readFileSync(outPath, "utf8") : "";
    if (current !== rendered) staleSvgs.push(fileName);
  } else {
    const current = existsSync(outPath) ? readFileSync(outPath, "utf8") : null;
    if (current !== rendered) writeFileSync(outPath, rendered);
  }
}

const currentReadme = readFileSync(README_PATH, "utf8");
const stampedReadme = stampSvgReferences(currentReadme, README_PATH, renderedSvgs);
if (checkOnly) {
  const readmeDrifted = stampedReadme !== currentReadme;
  if (staleSvgs.length > 0 || readmeDrifted) {
    if (staleSvgs.length > 0) {
      console.error(
        `README chart SVG drift detected (${staleSvgs.join(", ")}); run node tools/checks/gen-readme-charts.mjs`,
      );
    }
    if (readmeDrifted) {
      console.error(
        "README.md SVG cache-busting query params (?v=<sha8>) are out of sync; run node tools/checks/gen-readme-charts.mjs",
      );
    }
    process.exit(1);
  }
  console.log(`README charts: ${CHARTS.length} SVGs and README.md cache-busting refs up to date.`);
} else {
  if (stampedReadme !== currentReadme) writeFileSync(README_PATH, stampedReadme);
  console.log(`Generated ${CHARTS.length} SVGs in ${OUT_DIR} and synced README.md cache-busting refs`);
}
