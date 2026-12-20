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
