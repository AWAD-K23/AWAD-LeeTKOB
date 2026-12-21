import test from "node:test";
import assert from "node:assert/strict";
import http from "node:http";
import { spawn } from "node:child_process";

test("harness uses distinct accounts, stable request keys and counts final results", async () => {
  const accounts = new Set(), keys = new Set();
  let submitted = 0;
  const server = http.createServer(async (req, res) => {
    let raw = ""; for await (const chunk of req) raw += chunk;
    res.setHeader("Content-Type", "application/json");
    if (req.url === "/api/auth/login") {
      const body = JSON.parse(raw);
      accounts.add(body.email);
      res.setHeader("Set-Cookie", `session=${body.email}; HttpOnly`);
      res.writeHead(204).end();
    } else if (req.method === "POST") {
      assert.ok(req.headers.cookie);
      assert.ok(req.headers["idempotency-key"]);
      keys.add(req.headers["idempotency-key"]);
      res.writeHead(201).end(JSON.stringify({ id: `submission-${++submitted}` }));
    } else {
      res.end(JSON.stringify({ status: "completed", verdict: "Accepted" }));
    }
  });
  await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
  try {
    const child = spawn(process.execPath, ["load/run.mjs"], {
      env: { ...process.env, BASE_URL: `http://127.0.0.1:${server.address().port}`,
        LAB_ID: "fixture", STUDENTS_JSON: JSON.stringify(
          Array.from({ length: 3 }, (_, i) => ({ email: `test-${i}`, password: "fake" }))) },
    });
    let stdout = "", stderr = "";
    child.stdout.on("data", b => stdout += b);
    child.stderr.on("data", b => stderr += b);
    const code = await new Promise(resolve => child.on("close", resolve));
    assert.equal(code, 0, stderr);
    const result = JSON.parse(stdout);
    assert.equal(result.accepted, 3);
    assert.equal(result.finalCount, 3);
    assert.equal(result.duplicateResponseIDs, 0);
    assert.equal(result.http5xx, 0);
    assert.equal(accounts.size, 3);
    assert.equal(keys.size, 3);
    assert.ok(result.burstSpreadMS < 10000);
  } finally { await new Promise(resolve => server.close(resolve)); }
});

test("without LAB_ID the TA creates the lab, and the run reports the server's model ledger", async () => {
  let lab, submitted = 0;
  const labPosts = [], sources = [];
  const server = http.createServer(async (req, res) => {
    let raw = ""; for await (const chunk of req) raw += chunk;
    res.setHeader("Content-Type", "application/json");
    if (req.url === "/api/auth/login") {
      res.setHeader("Set-Cookie", `session=${JSON.parse(raw).email}; HttpOnly`);
      res.writeHead(204).end();
    } else if (req.method === "GET" && req.url === "/api/classes") {
      assert.equal(req.headers.cookie, "session=ta");
      res.end(JSON.stringify([{ id: "class-1" }]));
    } else if (req.method === "POST" && req.url === "/api/classes/class-1/labs") {
      assert.equal(req.headers.cookie, "session=ta");
      lab = JSON.parse(raw);
      res.writeHead(201).end(JSON.stringify({ id: "lab-new" }));
    } else if (req.method === "POST") {
      labPosts.push(req.url);
      sources.push(JSON.parse(raw).source);
      res.writeHead(201).end(JSON.stringify({ id: `submission-${++submitted}` }));
    } else if (req.url === "/api/observability/labs/lab-new") {
      assert.equal(req.headers.cookie, "session=ta");
      res.end(JSON.stringify({
        // The span list holds no provider spans (pushed out of its window); the count must
        // come from the server's modelCalls.submissions, not from the spans.
        modelCalls: { count: 5, submissions: 3, costMicroUsd: 120 }, budget: { capMicroUsd: 2000000 },
        spans: [{ stage: "http.request", submission_id: null }],
      }));
    } else {
      res.end(JSON.stringify({ status: "completed", verdict: "Accepted" }));
    }
  });
  await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
  try {
    const child = spawn(process.execPath, ["load/run.mjs"], {
      env: { ...process.env, BASE_URL: `http://127.0.0.1:${server.address().port}`, LAB_ID: "",
        TA_EMAIL: "ta", TA_PASSWORD: "fake", STUDENTS_JSON: JSON.stringify(
          Array.from({ length: 3 }, (_, i) => ({ email: `test-${i}`, password: "fake" }))) },
    });
    let stdout = "", stderr = "";
    child.stdout.on("data", b => stdout += b);
    child.stderr.on("data", b => stderr += b);
    const code = await new Promise(resolve => child.on("close", resolve));
    assert.equal(code, 0, stderr);
    const result = JSON.parse(stdout);
    assert.equal(result.lab, "lab-new");
    assert.deepEqual(labPosts, Array(3).fill("/api/labs/lab-new/submissions"));
    assert.ok(Date.parse(lab.deadline) > Date.now() + 3600 * 1000, "deadline leaves time to submit");
    assert.ok(lab.constraints.some(c => /^Do not use `/.test(c.description)), "one hard rule");
    assert.ok(lab.constraints.some(c => !c.description.includes("`")), "one model constraint");
    assert.equal(result.modelCallsAndCost.submissionsReachingModel, 3);
    assert.equal(result.modelCallsAndCost.modelCalls.costMicroUsd, 120);
    assert.deepEqual(result.statusCounts, { 201: 3 });
    // Evidence is checked against whole lines, so the default program spans several lines.
    assert.ok(sources.every(s => s.split("\n").length > 5 && s.includes("std::sort")));
  } finally { await new Promise(resolve => server.close(resolve)); }
});
