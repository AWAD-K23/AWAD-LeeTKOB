"""External local rehearsal observer, NOT distributed tracing/in-app metrics.

Runs in WSL with Docker access on the trusted host. It never attaches to or
mounts the Docker socket into student-code containers.
"""
import datetime
import json
import pathlib
import subprocess
import time
import sys

out = pathlib.Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)
container = "pa5c2-1797738300-249317-postgres-1"
sql = """
SELECT json_build_object(
 'pending',count(*) FILTER(WHERE j.status='pending'),
 'processing',count(*) FILTER(WHERE j.status='processing'),
 'completed',count(*) FILTER(WHERE j.status='completed'),
 'oldestSeconds',coalesce(max(extract(epoch from now()-j.created_at))
 FILTER(WHERE j.status IN ('pending','processing')),0))
FROM jobs j JOIN submissions s ON s.id=j.submission_id JOIN labs l ON l.id=s.lab_id
WHERE l.title LIKE 'PA5%' OR l.title='Real sandbox hard-rule rehearsal';
"""
firing = False
while not (out / "STOP").exists():
    now = datetime.datetime.now(datetime.timezone.utc).isoformat()
    p = subprocess.run(
        ["docker", "exec", container, "sh", "-c",
         'exec psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -c "$1"', "sh", sql],
        capture_output=True, text=True,
    )
    if p.returncode:
        sample = {"at": now, "error": p.stderr.strip()}
    else:
        sample = {"at": now, **json.loads(p.stdout)}
        high = sample["oldestSeconds"] > 30
        if high != firing:
            with (out / "alerts.jsonl").open("a") as f:
                f.write(json.dumps({
                    "at": now, "state": "FIRING" if high else "RESOLVED",
                    "rule": "oldest unfinished rehearsal job >30s",
                    "observedSeconds": sample["oldestSeconds"],
                    "kind": "external local observer; not deployed alertmanager",
                }) + "\n")
            firing = high
    with (out / "queue.jsonl").open("a") as f:
        f.write(json.dumps(sample) + "\n")
    # Host-wide CPU samples are observational; unrelated workloads also run here.
    stats = subprocess.run(
        ["docker", "stats", "--no-stream", "--format", "{{json .}}", container],
        capture_output=True, text=True,
    )
    with (out / "postgres-stats.jsonl").open("a") as f:
        f.write(json.dumps({"at": now, "output": stats.stdout.strip()}) + "\n")
    time.sleep(5)
