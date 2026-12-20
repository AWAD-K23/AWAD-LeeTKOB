"""Read-only Docker event audit for this exact rehearsal sandbox image."""
import datetime
import json
import subprocess
import sys

image, filename = sys.argv[1:]
events = subprocess.Popen(
    ["docker", "events", "--filter", f"image={image}", "--format", "{{json .}}"],
    stdout=subprocess.PIPE, text=True,
)
try:
    for line in events.stdout:
        event = json.loads(line)
        if event.get("Action") != "create":
            continue
        cid = event["Actor"]["ID"]
        p = subprocess.run(["docker", "inspect", cid], capture_output=True, text=True)
        if p.returncode:
            continue
        item = json.loads(p.stdout)[0]
        host = item["HostConfig"]
        entry = {
            "at": datetime.datetime.now(datetime.timezone.utc).isoformat(),
            "container": cid, "image": item["Image"],
            "user": item["Config"]["User"],
            "network": host["NetworkMode"], "memory": host["Memory"],
            "pidsLimit": host["PidsLimit"], "readOnly": host["ReadonlyRootfs"],
            "capDrop": host["CapDrop"], "securityOpt": host["SecurityOpt"],
            "binds": host["Binds"], "privileged": host["Privileged"],
            "tmpfs": host["Tmpfs"],
            "hasModelKey": any(x.startswith("MODEL_API_KEY=") for x in item["Config"]["Env"]),
        }
        with open(filename, "a") as f:
            f.write(json.dumps(entry) + "\n")
finally:
    events.terminate()
