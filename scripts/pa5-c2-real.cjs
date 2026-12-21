// Real local browser flow. Requires provisioned admin/TA/student accounts and
// a stopped isolated worker. Does not insert judge/review/publication data.
const { chromium, expect } = require("../frontend/node_modules/@playwright/test");
const fs = require("node:fs");
const { execFile } = require("node:child_process");
const { promisify } = require("node:util");
const run = promisify(execFile);
const base = process.env.C2_BASE_URL || "http://localhost:18089";
const out = "docs/PA5/evidence/real-flow";
fs.mkdirSync(out, { recursive: true });
const report = { sha: process.env.C2_SHA, startedAt: new Date().toISOString(), events: [] };
function event(name, data = {}) {
  report.events.push({ at: new Date().toISOString(), name, ...data });
  fs.writeFileSync(`${out}/result.json`, JSON.stringify(report, null, 2) + "\n");
}
async function login(page, role) {
  await page.goto(base);
  await page.getByRole("textbox", { name: "Email" }).fill(process.env[`C2_${role}_EMAIL`]);
  await page.getByRole("textbox", { name: "Password" }).fill(process.env.C2_PASSWORD);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/(labs|classes)$/);
}
async function read(page, path, body) {
  return page.evaluate(async ({ path, body }) => {
    const r = await fetch(`/api${path}`, body ? {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    } : {});
    return { status: r.status, body: await r.json().catch(() => null) };
  }, { path, body });
}
(async () => {
  const browser = await chromium.launch();
  try {
    const a = await browser.newContext({ timezoneId: "UTC", viewport: { width: 1440, height: 1100 } });
    const t = await browser.newContext({ timezoneId: "UTC", viewport: { width: 1440, height: 1100 } });
    const s = await browser.newContext({ timezoneId: "UTC", viewport: { width: 1440, height: 1100 } });
    const admin = await a.newPage(), ta = await t.newPage(), student = await s.newPage();
    await login(admin, "ADMIN");
    await admin.goto(`${base}/classes/new`);
    await admin.getByRole("textbox", { name: "Class name" }).fill(`PA5 real flow ${Date.now()}`);
    await admin.getByRole("radio", { name: new RegExp(process.env.C2_TA_EMAIL) }).check();
    await admin.getByRole("checkbox", { name: new RegExp(process.env.C2_STUDENT_EMAIL) }).check();
    await admin.getByRole("button", { name: "Create class", exact: true }).click();
    await expect(admin).toHaveURL(/\/classes\/[0-9a-f-]+$/);
    const classId = admin.url().split("/").pop();
    await login(ta, "TA");
    await ta.goto(`${base}/classes/${classId}/labs/new`);
    // Select the intended class explicitly; do not rely on async defaultValue.
    await ta.getByRole("combobox", { name: "Class", exact: true }).selectOption(classId);
    await ta.getByRole("textbox", { name: "Title", exact: true }).fill("Real sandbox hard-rule rehearsal");
    // An actual future cutoff, never moved after receiving the submission.
    const deadline = new Date(Date.now() + 120000);
    deadline.setUTCSeconds(0, 0);
    await ta.getByLabel("Deadline", { exact: true }).fill(deadline.toISOString().slice(0, 16));
    await ta.getByRole("textbox", { name: "Statement", exact: true }).fill("Read two integers and print them in ascending order. Do not call `std::sort`.");
    await ta.getByRole("textbox", { name: "Input", exact: true }).fill("9 2\n");
    await ta.getByRole("textbox", { name: "Expected output", exact: true }).fill("2 9\n");
    await ta.getByRole("textbox", { name: "Rule", exact: true }).fill("Do not call `std::sort`");
    await ta.getByRole("spinbutton", { name: "Deduction", exact: true }).fill("3");
    await ta.getByRole("button", { name: "Create lab", exact: true }).click();
    await expect(ta).toHaveURL(/\/labs\/[0-9a-f-]+$/, { timeout: 20000 });
    const labId = ta.url().split("/").pop();
    event("class/lab created through UI", { classId, labId, deadline: deadline.toISOString() });
    await login(student, "STUDENT");
    await student.goto(`${base}/labs/${labId}`);
    const code = "#include <algorithm>\n#include <iostream>\nint main() {\n  int a[2]; std::cin >> a[0] >> a[1];\n  std::sort(a, a + 2);\n  std::cout << a[0] << ' ' << a[1] << '\\n';\n}\n";
    await student.getByRole("textbox", { name: "C++ source", exact: true }).fill(code);
    await student.getByRole("button", { name: "Submit", exact: true }).click();
    await expect(student.getByRole("link", { name: "View submission", exact: true })).toBeVisible();
    const href = await student.getByRole("link", { name: "View submission", exact: true }).getAttribute("href");
    const submissionId = href.split("/").pop();
    event("submission queued", { submissionId, code });
    await student.screenshot({ path: `${out}/01-queued.png`, fullPage: true });
    let navigations = 0;
    student.on("framenavigated", frame => { if (frame === student.mainFrame()) navigations++; });
    const worker = await run("wsl.exe", ["-d", "Ubuntu-24.04", "--", "bash", process.env.C2_WORKER_SCRIPT], { timeout: 120000 });
    fs.writeFileSync(`${out}/worker.txt`, worker.stdout + worker.stderr);
    await expect(student.locator(".result-content")).toContainText("Accepted", { timeout: 30000 });
    expect(navigations).toBe(0);
    event("real worker Accepted; no student navigation/reload", { navigations });
    await student.screenshot({ path: `${out}/02-judge-live.png`, fullPage: true });
    await student.getByRole("link", { name: "View submission", exact: true }).click();
    const afterOpeningResult = navigations;
    await expect(student.getByText("Published marks will appear", { exact: false })).toBeVisible();
    const hidden = await read(student, `/submissions/${submissionId}/published-result`);
    expect(hidden.status).toBe(404);
    await ta.goto(`${base}/labs/${labId}/review`);
    const queue = await read(ta, `/labs/${labId}/review-queue`);
    expect(queue.body[0].source).toBe("hard_rule");
    expect(queue.body[0].verdict).toBe("violation");
    const early = await read(student, `/submissions/${submissionId}/constraints/${queue.body[0].constraintId}/appeals`, { explanation: "Early appeal before publication." });
    expect(early.status).toBe(409);
    // Wait for the real cutoff; publication polling runs every five seconds.
    await expect(ta.getByText(/· elapsed/)).toBeVisible({ timeout: 150000 });
    await expect(ta.getByRole("button", { name: "Publish marks", exact: true })).toBeDisabled();
    const progress = await read(ta, `/labs/${labId}/publication`);
    const blocked = await read(ta, `/labs/${labId}/publish`, { reviewRevision: progress.body.reviewRevision });
    expect(blocked.status).toBe(409);
    event("Publish blocked with pending hard-rule review; student deductions hidden", { hidden, early, blocked, queue: queue.body });
    await ta.screenshot({ path: `${out}/03-pending-publish-blocked.png`, fullPage: true });
    await student.screenshot({ path: `${out}/04-before-publish.png`, fullPage: true });
    const finding = ta.locator("li.panel").filter({ hasText: "Do not call `std::sort`" });
    await finding.getByRole("spinbutton", { name: "Evidence line for a violation" }).fill("5");
    await finding.getByRole("button", { name: "Confirm violation", exact: true }).click();
    await expect(finding).toContainText("TA decision: violation");
    event("TA confirms violation through UI");
    const afterReview = await read(student, `/submissions/${submissionId}/published-result`);
    expect(afterReview.status).toBe(404);
    await expect(ta.getByRole("button", { name: "Publish marks", exact: true })).toBeEnabled({ timeout: 15000 });
    await ta.getByRole("button", { name: "Publish marks", exact: true }).click();
    await expect(ta.getByText("Marks published for this review revision.")).toBeVisible();
    await expect(student.locator(".published-mark")).toContainText("7 / 10", { timeout: 15000 });
    event("UI Publish; current deduction/mark visible by polling");
    await student.screenshot({ path: `${out}/05-published-live.png`, fullPage: true });
    const deduction = student.locator(".appeal-deduction");
    await deduction.getByRole("textbox").fill("Please reconsider this deduction after reviewing my explanation.");
    await deduction.getByRole("button", { name: "Appeal this deduction" }).click();
    await expect(deduction).toContainText("pending");
    const appeal = ta.locator(".appeal-review-card");
    await appeal.getByRole("textbox", { name: "TA decision reason (required for either decision)" }).fill("Reconsidered the submitted explanation and removed the deduction for this rehearsal.");
    await appeal.getByRole("button", { name: "Accept and remove deduction" }).click();
    await expect(student.locator(".published-mark")).toContainText("10 / 10", { timeout: 15000 });
    await expect(deduction).toContainText("Reconsidered the submitted explanation");
    event("appeal accepted by TA control; student mark/reason updated without reload", {
      navigationsAfterOpeningResult: navigations - afterOpeningResult,
      result: await read(student, `/submissions/${submissionId}/published-result`),
    });
    expect(navigations).toBe(afterOpeningResult);
    await student.screenshot({ path: `${out}/06-appeal-live.png`, fullPage: true });
    await ta.screenshot({ path: `${out}/07-ta-final.png`, fullPage: true });
    report.finishedAt = new Date().toISOString();
    event("PASS real hard-rule flow; model off; no seeded outcome rows");
  } catch (error) {
    event("FIRST FAILURE", { message: error.stack });
    throw error;
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
