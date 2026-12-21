// PA#5 criterion 2 rehearsal against a deployment, through the same API the pages use.
// Usage: BASE_URL=https://host ACCOUNTS_FILE=/path/pa5-accounts.json node scripts/pa5-public-walkthrough.mjs
// ACCOUNTS_FILE is the private file written by deploy/vm-pa5-accounts.py. ROLE_SET=load (default)
// uses the load-test TA and two load-test students, so the graders' marking class stays clean;
// ROLE_SET=marking uses the marking TA and students. Prints a JSON report; never prints passwords.
import { readFileSync } from "node:fs";
import { randomUUID } from "node:crypto";

const base = (process.env.BASE_URL || "").replace(/\/$/, "");
const file = JSON.parse(readFileSync(process.env.ACCOUNTS_FILE, "utf8"));
const marking = process.env.ROLE_SET === "marking";
const ta = marking ? file.accounts.ta : file.accounts.loadTa;
const s1 = marking ? file.accounts.student1 : file.loadStudents[78];
const s2 = marking ? file.accounts.student2 : file.loadStudents[79];
const classId = marking ? file.classes.marking.id : file.classes.load.id;
const report = { base, roleSet: marking ? "marking" : "load", startedAt: new Date().toISOString(), steps: [] };
const sleep = ms => new Promise(r => setTimeout(r, ms));
function step(name, ok, data = {}) {
  report.steps.push({ at: new Date().toISOString(), name, ok, ...data });
  console.error(`${ok ? "PASS" : "FAIL"} ${name}`);
}

async function http(cookie, path, body, extra = {}) {
  const headers = { Cookie: cookie || "", ...extra };
  if (body !== undefined) Object.assign(headers, { Origin: base, "Content-Type": "application/json" });
  const r = await fetch(`${base}/api${path}`, {
    method: body === undefined ? "GET" : "POST", headers,
    body: body === undefined ? undefined : JSON.stringify(body), signal: AbortSignal.timeout(20000),
  });
  const text = await r.text();
  let json; try { json = JSON.parse(text); } catch { json = text; }
  return { status: r.status, body: json, cookie: r.headers.get("set-cookie")?.split(";")[0] };
}
async function login(account) {
  const r = await http("", "/auth/login", { email: account.email, password: account.password });
  if (r.status !== 204 || !r.cookie) throw Error(`sign-in ${account.email}: ${r.status}`);
  return r.cookie;
}
const [taC, c1, c2] = [await login(ta), await login(s1), await login(s2)];
const version = await http("", "/version");
report.commit = version.body?.commit;

// Step 1: lab with tests and two constraints, one hard rule and one for the model.
const deadline = new Date(Date.now() + Number(process.env.DEADLINE_SECONDS || 150) * 1000);
const lab = await http(taC, `/classes/${classId}/labs`, {
  title: `Walkthrough rehearsal ${new Date().toISOString().slice(0, 16)}Z`,
  statement: "Read two integers and print them in non-decreasing order, separated by one space.",
  deadline: deadline.toISOString(),
  tests: [{ input: "2 1\n", expectedOutput: "1 2\n" }, { input: "-5 7\n", expectedOutput: "-5 7\n" }],
  constraints: [
    { description: "Do not use `std::sort`.", deduction: 2 },
    { description: "Give every variable a descriptive name of at least three characters.", deduction: 1 },
  ],
});
step("1 TA creates lab (hard rule + model constraint)", lab.status === 201, { status: lab.status, lab: lab.body?.id, deadline });
const labId = lab.body.id;

// Step 2: compliant and violating submissions; watch status change from queued to final.
const good = "#include <iostream>\nint main() {\n    int first = 0;\n    int second = 0;\n    std::cin >> first >> second;\n    if (first > second) {\n        int swapped = first;\n        first = second;\n        second = swapped;\n    }\n    std::cout << first << ' ' << second << '\\n';\n    return 0;\n}\n";
const bad = "#include <algorithm>\n#include <iostream>\nint main() {\n    int a[2];\n    std::cin >> a[0] >> a[1];\n    std::sort(a, a + 2);\n    std::cout << a[0] << ' ' << a[1] << '\\n';\n    return 0;\n}\n";
async function submit(cookie, source) {
  return http(cookie, `/labs/${labId}/submissions`, { source }, { "Idempotency-Key": randomUUID() });
}
const sub1 = await submit(c1, good), sub2 = await submit(c2, bad);
step("2 both students submit", sub1.status === 201 && sub2.status === 201, { status: [sub1.status, sub2.status] });
async function watch(cookie, id) {
  const seen = [];
  for (let i = 0; i < 120; i++) {
    const r = await http(cookie, `/submissions/${id}`);
    const label = `${r.body?.status}${r.body?.verdict ? ":" + r.body.verdict : ""}`;
    if (seen.at(-1) !== label) seen.push(label);
    if (["completed", "failed"].includes(r.body?.status)) return { seen, final: r.body };
    await sleep(1000);
  }
  return { seen };
}
const [w1, w2] = await Promise.all([watch(c1, sub1.body.id), watch(c2, sub2.body.id)]);
step("2 status moves to a final judge result (polled, as the page does)", !!w1.final && !!w2.final,
  { student1: w1.seen, student2: w2.seen, keys: Object.keys(w2.final || {}) });

// Step 2: early appeal before publication must be refused.
const queue0 = await http(taC, `/labs/${labId}/review-queue`);
const someConstraint = (Array.isArray(queue0.body) ? queue0.body : [])[0]?.constraintId;
const early = await http(c2, `/submissions/${sub2.body.id}/constraints/${someConstraint}/appeals`,
  { explanation: "I did not break this rule." });
step("2 early appeal refused", early.status >= 400 && early.status < 500, { status: early.status, type: early.body?.type, title: early.body?.title });

// Step 3: wait for the server to say the deadline has passed (FAQ-12; never trust the local
// clock: the PC that wrote this ran 1 min 45 s fast), review the queue, publish.
for (let i = 0; i < 600; i++) {
  const p = await http(taC, `/labs/${labId}/publication`);
  if (p.body?.deadlineReached) break;
  await sleep(2000);
}
const queue = await http(taC, `/labs/${labId}/review-queue`);
report.queueShape = (Array.isArray(queue.body) ? queue.body : []).map(i => Object.keys(i));
const decisions = [];
for (const item of Array.isArray(queue.body) ? queue.body : []) {
  const mine = item.submissionId === sub2.body.id;
  const evidence = (item.evidence || []).map(e => ({ line: e.line, text: e.text }));
  const decision = mine && evidence.length ? "violation" : "pass";
  const r = await http(taC, `/labs/${labId}/submissions/${item.submissionId}/constraints/${item.constraintId}/review`,
    { decision, evidence: decision === "pass" ? [] : evidence });
  decisions.push({ student: mine ? 2 : 1, verdict: item.verdict, decision, status: r.status });
}
step("3 TA works through the review queue", decisions.every(d => d.status < 300), { decisions });
const progress = await http(taC, `/labs/${labId}/publication`);
const pub = await http(taC, `/labs/${labId}/publish`, { reviewRevision: progress.body?.reviewRevision });
step("3 Publish", pub.status < 300, { status: pub.status, type: pub.body?.type, progress: progress.body });

// Step 4: each student reads the published mark and the deduction.
const r1 = await http(c1, `/submissions/${sub1.body.id}/published-result`);
const r2 = await http(c2, `/submissions/${sub2.body.id}/published-result`);
step("4 students read published marks", r1.status === 200 && r2.status === 200, { student1: r1.body, student2: r2.body });

// Step 5: student 2 appeals a deduction; TA rejects with a reason; reopening is refused (FAQ-14).
const deductions = r2.body?.deductions || r2.body?.constraints || [];
const target = deductions.find(d => (d.deduction ?? d.points ?? 0) > 0) || deductions[0];
const targetId = target?.constraintId ?? target?.id;
const appeal = await http(c2, `/submissions/${sub2.body.id}/constraints/${targetId}/appeals`,
  { explanation: "I believe this deduction is wrong for my submission." });
step("5 student 2 appeals", appeal.status === 201, { status: appeal.status, body: appeal.body });
const appeals = await http(taC, `/labs/${labId}/appeals`);
const pending = (Array.isArray(appeals.body) ? appeals.body : appeals.body?.appeals || [])[0];
const reject = await http(taC, `/labs/${labId}/appeals/${pending?.id}/decision`,
  { decision: "rejected", reason: "The submission calls std::sort, which the lab forbids." });
step("5 TA rejects with a reason", reject.status < 300, { status: reject.status, body: reject.body });
const after = await http(c2, `/submissions/${sub2.body.id}/published-result`);
step("5 student 2 sees the rejection reason", JSON.stringify(after.body).includes("forbids"), { body: after.body });
const again = await http(c2, `/submissions/${sub2.body.id}/constraints/${targetId}/appeals`,
  { explanation: "Please look at it again." });
step("5 reopening a rejected appeal is refused (FAQ-14)", again.status >= 400 && again.status < 500, { status: again.status, type: again.body?.type });

// Step 6: student 1 tries to appeal student 2's submission.
const cross = await http(c1, `/submissions/${sub2.body.id}/constraints/${targetId}/appeals`,
  { explanation: "Appealing someone else's deduction." });
step("6 cross-student appeal refused", cross.status >= 400 && cross.status < 500, { status: cross.status, type: cross.body?.type });

report.finishedAt = new Date().toISOString();
report.passed = report.steps.every(s => s.ok);
console.log(JSON.stringify(report, null, 2));
