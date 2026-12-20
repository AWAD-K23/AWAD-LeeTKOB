// Trusted read-only monitor. TA cookie is supplied privately, never logged.
// GET evaluates/persists derived SLO alert state, not student marks.
const base = process.env.BASE_URL;
const lab = process.env.LAB_ID;
const cookie = process.env.TA_COOKIE;
if (!base || !lab || !cookie) throw Error("BASE_URL, LAB_ID, TA_COOKIE required");
let previous;
while (true) {
  const r = await fetch(`${base}/api/observability/labs/${encodeURIComponent(lab)}`, {
    headers: { Cookie: cookie }, signal: AbortSignal.timeout(10000),
  });
  if (!r.ok) throw Error(`monitor HTTP ${r.status}`);
  const d = await r.json();
  if (previous !== d.slo.state) {
    console.log(JSON.stringify({ time: new Date().toISOString(), level: "info",
      service: "slo-monitor", labId: lab, state: d.slo.state, slo: d.slo }));
    previous = d.slo.state;
  }
  await new Promise(resolve => setTimeout(resolve, 5000));
}
