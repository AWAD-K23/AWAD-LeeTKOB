// No dependencies: Node 22+. Uses only BASE_URL and credential inputs.
// Authenticates before the burst; every student submits once with one stable key.
import { randomUUID } from "node:crypto";
import { writeFile } from "node:fs/promises";
// Optional TA_EMAIL/TA_PASSWORD: without LAB_ID the TA creates a fresh lab first, and after the
// drain the harness reads that lab's model calls and cost from the TA-scoped telemetry endpoint.
const base = process.env.BASE_URL?.replace(/\/$/, "");
const students = JSON.parse(process.env.STUDENTS_JSON || "[]");
const ta = process.env.TA_EMAIL && process.env.TA_PASSWORD
  ? { email: process.env.TA_EMAIL, password: process.env.TA_PASSWORD } : null;
let lab = process.env.LAB_ID;
const count = Number(process.env.COUNT || students.length);
if (!base || !(lab || ta) || students.length < count || !count) {
  throw Error("BASE_URL, STUDENTS_JSON and LAB_ID (or TA_EMAIL and TA_PASSWORD) required");
}
if (new Set(students.slice(0, count).map(s => s.email)).size !== count) throw Error("Students must be distinct");
// A multi-line program as students write it: passes the tests, breaks the hard rule (std::sort)
// and the model constraint (variable `a`). A one-line program made the evidence guardrail, which
// accepts only whole submitted lines, return unsure for 37 of 80 model verdicts on 21 Dec.
const source = process.env.SOURCE || [
  "#include <algorithm>",
  "#include <iostream>",
  "",
  "int main() {",
  "    int a[2];",
  "    std::cin >> a[0] >> a[1];",
  "    std::sort(a, a + 2);",
  "    std::cout << a[0] << ' ' << a[1] << '\\n';",
  "    return 0;",
  "}",
  "",
].join("\n");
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
async function login(account) {
  return http("/auth/login", {
    method: "POST", headers: { Origin: base, "Content-Type": "application/json" },
    body: JSON.stringify({ email: account.email, password: account.password }),
  });
}
let taCookie;
if (ta) {
  const r = await login(ta);
  if (r.status !== 204 || !r.cookie) throw Error(`TA sign-in returned ${r.status}`);
  taCookie = r.cookie;
}
if (!lab) {
  // One hard rule (decided without the model) and one constraint only the model can decide,
  // so the run exercises the sandbox, the rules and the provider for every submission.
  const classes = await http("/classes", { headers: { Cookie: taCookie } });
  const klass = (Array.isArray(classes.body) ? classes.body : [])
    .find(c => !process.env.CLASS_ID || c.id === process.env.CLASS_ID);
  if (!klass) throw Error(`TA has no class (GET /classes returned ${classes.status})`);
  const created = await http(`/classes/${klass.id}/labs`, {
    method: "POST", headers: { Origin: base, Cookie: taCookie, "Content-Type": "application/json" },
    body: JSON.stringify({
      title: `Load test ${new Date().toISOString().slice(0, 19)}Z`,
      statement: "Read two integers and print them in non-decreasing order, separated by one space.",
      deadline: new Date(Date.now() + 48 * 3600 * 1000).toISOString(),
      tests: [{ input: "2 1\n", expectedOutput: "1 2\n" }, { input: "-5 7\n", expectedOutput: "-5 7\n" }],
      constraints: [
        { description: "Do not use `std::sort`.", deduction: 2 },
        { description: "Give every variable a descriptive name of at least three characters.", deduction: 1 },
      ],
    }),
  });
  if (created.status !== 201 || !created.body?.id) throw Error(`Lab creation returned ${created.status}`);
  lab = created.body.id;
}
result.lab = lab;
console.error(`lab ${lab}`); // stderr, so the dashboard can be opened on this lab during the run
const accounts = [];
// Bounded authentication avoids generating a separate password-hash load test.
for (let n = 0; n < count; n += 4) {
  await Promise.all(students.slice(n, Math.min(count, n + 4)).map(async s => {
    const signIn = await login(s);
    if (signIn.status !== 204 || !signIn.cookie) result.authFailures.push({ email: s.email, status: signIn.status });
    else accounts.push({ email: s.email, cookie: signIn.cookie, key: randomUUID() });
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
  statusCounts: result.requests.reduce((counts, r) => {
    const key = r.status ?? `error:${r.error}`; counts[key] = (counts[key] || 0) + 1; return counts;
  }, {}),
  failedFinals: result.finals.filter(r => r.status === "failed").length,
  modelCallsAndCost: "Run with TA_EMAIL/TA_PASSWORD to read the server ledger; never inferred from verdicts.",
});
if (taCookie) {
  // The server's own ledger for this lab, read once after the drain (TA-scoped, payload-free).
  const t = await http(`/observability/labs/${lab}`, { headers: { Cookie: taCookie } });
  if (t.status === 200 && t.body && typeof t.body === "object") {
    // The server counts distinct submissions over all of the lab's provider calls. Counting spans
    // here undercounted (19 of 80): the endpoint returns only the newest 1,000 spans.
    result.modelCallsAndCost = {
      submissionsReachingModel: t.body.modelCalls?.submissions ?? null, modelCalls: t.body.modelCalls,
      budget: t.body.budget, unsureShare: t.body.unsureShare, judgeDuration: t.body.judgeDuration,
      slo: t.body.slo, queueDepthAtEnd: t.body.queueDepth,
    };
  } else result.modelCallsAndCost = { error: `observability returned ${t.status}` };
}
console.log(JSON.stringify(result, null, 2));
if (process.env.OUTPUT) await writeFile(process.env.OUTPUT, JSON.stringify(result, null, 2) + "\n");
if (result.accepted !== count || result.finalCount !== count || result.burstSpreadMS > 10000 ||
    result.http5xx || result.duplicateResponseIDs || result.finals.some(r => r.verdict === "Judge Error")) process.exitCode = 1;
