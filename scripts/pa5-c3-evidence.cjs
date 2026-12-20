// One fresh model-off sandbox trace and a scoped SLO firing/recovery drill.
// The recovery cohort is sequential, not another load burst or C2 walkthrough.
const { chromium, expect } = require("../frontend/node_modules/@playwright/test");
const fs = require("node:fs");
const { execFile } = require("node:child_process");
const { promisify } = require("node:util");
const run = promisify(execFile);
const base = process.env.C3_BASE_URL || "http://localhost:18089";
const credentials = JSON.parse(fs.readFileSync(process.env.C3_CREDENTIALS, "utf8").replace(/^\uFEFF/, ""));
const dir = "docs/PA5/evidence/c3";
fs.mkdirSync(dir, { recursive: true });
const report = { sha: process.env.C3_SHA, startedAt: new Date().toISOString(), events: [] };
const event = (name, data = {}) => {
  report.events.push({ at: new Date().toISOString(), name, ...data });
  fs.writeFileSync(`${dir}/run.json`, JSON.stringify(report, null, 2) + "\n");
};
async function login(page, email) {
  await page.goto(base);
  await page.getByRole("textbox", { name: "Email" }).fill(email);
  await page.getByRole("textbox", { name: "Password" }).fill(credentials.password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/(labs|classes)$/);
}
async function api(page, path, body) {
  return page.evaluate(async ({ path, body }) => {
    const r = await fetch("/api" + path, body ? {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    } : {});
    const text = await r.text();
    return { status: r.status, body: text ? JSON.parse(text) : null };
  }, { path, body });
}
(async () => {
  const browser = await chromium.launch();
  try {
    const studentContext = await browser.newContext({ viewport: { width: 1600, height: 1000 } });
    const taContext = await browser.newContext({ viewport: { width: 1600, height: 1100 } });
    const adminContext = await browser.newContext();
    const admin = await adminContext.newPage(), ta = await taContext.newPage(), student = await studentContext.newPage();
    await login(admin, credentials.admin);
    const people = (await api(admin, "/people")).body;
    const teacher = people.find(p => p.email === credentials.ta);
    const pupil = people.find(p => p.email === credentials.student);
    const cls = await api(admin, "/classes", { name: "C3 scoped SLO drill " + Date.now(), taId: teacher.id, studentIds: [pupil.id] });
    expect(cls.status).toBe(201);
    await login(ta, credentials.ta);
    const lab = await api(ta, `/classes/${cls.body.id}/labs`, {
      title: "C3 trace and alert drill", deadline: new Date(Date.now() + 3600000).toISOString(),
      statement: "Read two integers and print ascending; do not call std::sort.",
      tests: [{ input: "9 2\n", expectedOutput: "2 9\n" }],
      constraints: [{ description: "Do not call `std::sort`", deduction: 3 }, { description: "Use a divide-and-conquer algorithm", deduction: 2 }],
    });
    expect(lab.status).toBe(201);
    const labId = lab.body.id;
    event("fresh lab setup; no seeded outcomes", { labId });
    await login(student, credentials.student);
    await student.goto(`${base}/labs/${labId}`);
    await student.getByRole("textbox", { name: "C++ source", exact: true }).fill(
      "#include <algorithm>\n#include <iostream>\nint main(){int a[2];std::cin>>a[0]>>a[1];std::sort(a,a+2);std::cout<<a[0]<<' '<<a[1]<<'\\n';}\n"
    );
    await student.getByRole("button", { name: "Submit", exact: true }).click();
    const link = student.getByRole("link", { name: "View submission", exact: true });
    await expect(link).toBeVisible();
    const submissionId = (await link.getAttribute("href")).split("/").pop();
    event("intake queued; consumer deliberately stopped", { submissionId });
    await ta.goto(`${base}/api/observability`);
    await ta.locator("#lab").selectOption(labId);
    await ta.locator("#filter").fill(submissionId);
    await expect(ta.locator("#status")).toContainText("FIRING", { timeout: 100000 });
    const firing = await api(ta, `/observability/labs/${labId}`);
    expect(firing.status).toBe(200);
    expect(firing.body.slo.state).toBe("FIRING");
    fs.writeFileSync(`${dir}/firing.json`, JSON.stringify(firing.body, null, 2) + "\n");
    await ta.screenshot({ path: `${dir}/01-slo-firing.png`, fullPage: true });
    event("95%-within-60s alert actually fired", { slo: firing.body.slo });
    // Start the trusted WSL worker only after the actual alert fired.
    const worker = await run("wsl.exe", ["-d", "Ubuntu-24.04", "--", "bash", process.env.C3_WORKER_ONCE], { timeout: 120000 });
    fs.writeFileSync(`${dir}/worker-first.txt`, worker.stdout + worker.stderr);
    await expect(student.locator(".result-content")).toContainText("Accepted", { timeout: 20000 });
    const first = (await api(ta, `/observability/labs/${labId}`)).body;
    const spans = first.spans.filter(s => s.submission_id === submissionId);
    for (const stage of ["http.intake", "queue.wait.wall", "worker.process", "judge", "sandbox.run", "rules", "sandbox.analyze", "model.stage", "result.store"]) {
      expect(spans.some(s => s.stage === stage), `missing ${stage}`).toBe(true);
    }
    expect(spans.find(s => s.stage === "model.stage").outcome).toBe("skipped_disabled");
    expect(first.modelCalls.count).toBe(0);
    expect(first.unsureShare).toBe(0.5);
    expect(first.slo.state).toBe("FIRING"); // Completing late does NOT repair latency.
    fs.writeFileSync(`${dir}/trace.json`, JSON.stringify({ submissionId, spans }, null, 2) + "\n");
    await ta.screenshot({ path: `${dir}/02-correlated-trace.png`, fullPage: true });
    event("real sandbox trace complete; late result still breaches SLO", { submissionId, spanCount: spans.length });
    // One breach requires nineteen timely results to restore >=95%.
    await run("wsl.exe", ["-d", "Ubuntu-24.04", "--", "bash", process.env.C3_WORKER_START], { timeout: 20000 });
    for (let i = 0; i < 19; i++) {
      const response = student.waitForResponse(r => r.request().method() === "POST" && r.url().endsWith(`/labs/${labId}/submissions`));
      await student.getByRole("button", { name: "Submit", exact: true }).click();
      const r = await response;
      expect(r.status()).toBe(201);
      const created = await r.json();
      await expect.poll(async () => (await api(student, `/submissions/${created.id}`)).body?.verdict, { timeout: 55000, intervals: [1500] }).toBe("Accepted");
      event("sequential timely recovery result", { index: i + 1, submissionId: created.id });
    }
    const final = (await api(ta, `/observability/labs/${labId}`)).body;
    expect(final.slo.state).toBe("RESOLVED");
    expect(Number(final.slo.eligible)).toBe(20);
    expect(Number(final.slo.breached)).toBe(1);
    expect(final.queueDepth).toBe(0);
    expect(final.modelCalls.count).toBe(0);
    expect(final.budget.modelEnabled).toBe(false);
    expect(final.alerts.map(a => a.state)).toEqual(["FIRING", "RESOLVED"]);
    const denied = await api(student, `/observability/labs/${labId}`);
    expect(denied.status).toBe(403);
    for (const secret of ["#include", "std::cin", credentials.password, credentials.student, "private", '"prompt"', '"source"']) {
      expect(JSON.stringify(final)).not.toContain(secret);
    }
    await expect(ta.locator("#status")).toContainText("RESOLVED", { timeout: 10000 });
    fs.writeFileSync(`${dir}/dashboard.json`, JSON.stringify(final, null, 2) + "\n");
    await ta.screenshot({ path: `${dir}/03-dashboard-resolved.png`, fullPage: true });
    event("PASS scoped alert resolved by 19 timely real results; not expiry", { slo: final.slo });
    report.finishedAt = new Date().toISOString();
    event("PASS C3 local/model-off evidence; real provider unverified");
  } catch (error) { event("FIRST FAILURE", { message: error.stack }); throw error; }
  finally { await browser.close(); }
})().catch(e => { console.error(e); process.exitCode = 1; });
