// No dependencies: Node 22+. Uses only BASE_URL and credential inputs.
// Authenticates before the burst; every student submits once with one stable key.
import { randomUUID } from "node:crypto";
import { writeFile } from "node:fs/promises";
const base = process.env.BASE_URL?.replace(/\/$/, "");
const students = JSON.parse(process.env.STUDENTS_JSON || "[]");
const lab = process.env.LAB_ID;
const count = Number(process.env.COUNT || students.length);
if (!base || !lab || students.length < count || !count) throw Error("BASE_URL, LAB_ID and STUDENTS_JSON required");
if (new Set(students.slice(0, count).map(s => s.email)).size !== count) throw Error("Students must be distinct");
const source = process.env.SOURCE || "#include <algorithm>\n#include <iostream>\nint main(){int a[2]; std::cin>>a[0]>>a[1]; std::sort(a,a+2); std::cout<<a[0]<<' '<<a[1]<<'\\n';}\n";
const start = Date.now();
const result = {
  startedAt: new Date(start).toISOString(), base, lab,
  sha: process.env.CANDIDATE_SHA || "unverified", modelMode: process.env.MODEL_MODE || "unknown",
  requested: count, http5xx: 0, authFailures: [], requests: [], finals: [],
};
async function http(path, options = {}) {
  const r = await fetch(`${base}/api${path}`, { ...options, signal: AbortSignal.timeout(20000) });
  if (r.status >= 500) result.http5xx++;
  const text = await r.text();
  let body; try { body = JSON.parse(text); } catch { body = text; }
  return { status: r.status, cookie: r.headers.get("set-cookie")?.split(";")[0], body };
}
const accounts = [];
// Bounded authentication avoids generating a separate password-hash load test.
for (let n = 0; n < count; n += 4) {
  await Promise.all(students.slice(n, Math.min(count, n + 4)).map(async s => {
    const login = await http("/auth/login", {
      method: "POST", headers: { Origin: base, "Content-Type": "application/json" },
      body: JSON.stringify(s),
    });
    if (login.status !== 204 || !login.cookie) result.authFailures.push({ email: s.email, status: login.status });
    else accounts.push({ email: s.email, cookie: login.cookie, key: randomUUID() });
  }));
}
if (accounts.length !== count) throw Error(`Authentication incomplete: ${JSON.stringify(result.authFailures)}`);
const burstAt = Date.now();
await Promise.all(accounts.map(async account => {
  const sent = Date.now();
  let response, error, attempts = 0;
  for (; attempts < 4; attempts++) {
    try {
      response = await http(`/labs/${lab}/submissions`, {
        method: "POST", headers: {
          Origin: base, Cookie: account.cookie, "Content-Type": "application/json",
          "Idempotency-Key": account.key,
        }, body: JSON.stringify({ source }),
      });
      if (response.status !== 429) break;
    } catch (e) { error = e.message; }
    await new Promise(resolve => setTimeout(resolve, 300));
  }
  result.requests.push({
    email: account.email, sentAt: new Date(sent).toISOString(), sentOffsetMS: sent - burstAt,
    responseMS: Date.now() - sent, attempts: attempts + 1,
    status: response?.status ?? null, id: response?.body?.id ?? null, error,
  });
}));
const accepted = result.requests.filter(r => r.status === 201 && r.id);
result.burstSpreadMS = Math.max(...result.requests.map(r => r.sentOffsetMS));
const pending = new Map(accepted.map(r => [r.id, r]));
const until = burstAt + Number(process.env.TIMEOUT_MS || 900000);
while (pending.size && Date.now() < until) {
  await Promise.all([...pending.values()].map(async request => {
    const account = accounts.find(a => a.email === request.email);
    try {
      const r = await http(`/submissions/${request.id}`, { headers: { Cookie: account.cookie } });
      if (r.status === 200 && ["completed", "failed"].includes(r.body.status)) {
        result.finals.push({
          id: request.id, verdict: r.body.verdict, status: r.body.status,
          observedAt: new Date().toISOString(), totalMS: Date.now() - Date.parse(request.sentAt),
        });
        pending.delete(request.id);
      }
    } catch { /* Next bounded observation retry; no resubmission. */ }
  }));
  if (pending.size) await new Promise(resolve => setTimeout(resolve, 2000));
}
function percentile(values, p) {
  const sorted = [...values].sort((a, b) => a - b);
  return sorted[Math.max(0, Math.ceil(sorted.length * p) - 1)] ?? null;
}
Object.assign(result, {
  finishedAt: new Date().toISOString(), accepted: accepted.length,
  finalCount: result.finals.length, remaining: [...pending.keys()],
  duplicateResponseIDs: accepted.length - new Set(accepted.map(r => r.id)).size,
  requestP50MS: percentile(result.requests.map(r => r.responseMS), .5),
  requestP95MS: percentile(result.requests.map(r => r.responseMS), .95),
  verdictP50MS: percentile(result.finals.map(r => r.totalMS), .5),
  verdictP95MS: percentile(result.finals.map(r => r.totalMS), .95),
  queueDrainObservedMS: Date.now() - burstAt,
  modelCallsAndCost: "Must reconcile against the server model_calls ledger; not inferred from verdicts.",
});
console.log(JSON.stringify(result, null, 2));
if (process.env.OUTPUT) await writeFile(process.env.OUTPUT, JSON.stringify(result, null, 2) + "\n");
if (result.accepted !== count || result.finalCount !== count || result.burstSpreadMS > 10000 ||
    result.http5xx || result.duplicateResponseIDs || result.finals.some(r => r.verdict === "Judge Error")) process.exitCode = 1;
