// A bounded snapshot of the external local observer, not a production dashboard.
const fs = require("node:fs");
const path = require("node:path");
const { chromium } = require("../frontend/node_modules/@playwright/test");
(async () => {
  const text = fs.readFileSync("docs/PA5/evidence/observability/queue.jsonl", "utf8");
  const samples = text.trim().split("\n").map(line => JSON.parse(line)).filter(s => !s.error);
  const s = samples.at(-1);
  if (!s) throw Error("No real samples");
  const max = Math.max(1, ...samples.map(s => s.pending + s.processing));
  const points = samples.map((s, i) => `${30 + 1000 * i / Math.max(1, samples.length - 1)},${210 - 180 * (s.pending + s.processing) / max}`).join(" ");
  const html = `<!doctype html><meta charset="utf-8"><title>PA5 local observer</title>
  <style>body{font:18px system-ui;background:#10202c;color:#e9f2f8;margin:45px}small{color:#b4c6d3}.cards{display:flex;gap:30px}.card{padding:24px;background:#203647;border-radius:12px;min-width:200px}b{display:block;font-size:34px}svg{background:#203647;border-radius:12px;margin-top:20px}li{margin:15px}</style>
  <h1>PA5 — external local queue observer</h1><p>Observed ${s.at} · candidate a32286d · MODEL_OFF=1 · real restricted sandbox</p>
  <div class="cards"><div class="card">Pending<b>${s.pending}</b></div><div class="card">Processing<b>${s.processing}</b></div><div class="card">Completed<b>${s.completed}</b></div><div class="card">Oldest unfinished<b>${Number(s.oldestSeconds).toFixed(1)}s</b></div></div>
  <h2>Unfinished jobs over sampled time</h2><svg width="1080" height="240"><polyline fill="none" stroke="#66daac" stroke-width="3" points="${points}"/><text x="30" y="25" fill="white">Peak unfinished: ${max}</text></svg>
  <ul><li>Warning: oldest unfinished &gt;30s; firing/resolved history recorded independently.</li>
  <li>HTTP rate/error, judge-only duration and distributed trace: NOT instrumented here.</li>
  <li>Provider count/latency/tokens: no real model run; ledger reconciliation required for cost.</li>
  <li>Samples cover only isolated rehearsal lab titles; this is NOT the complete rubric dashboard.</li></ul>`;
  fs.mkdirSync("load/evidence", { recursive: true });
  fs.writeFileSync("load/evidence/dashboard.html", html);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 1100 } });
    await page.goto(require("node:url").pathToFileURL(path.resolve("load/evidence/dashboard.html")).href);
    await page.screenshot({ path: "load/evidence/dashboard.png", fullPage: true });
  } finally { await browser.close(); }
})().catch(e => { console.error(e); process.exitCode = 1; });
