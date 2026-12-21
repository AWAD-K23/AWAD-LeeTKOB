#!/usr/bin/env python3
"""Create the PA#5 marking accounts and classes on the deployment VM.

Run it yourself on the VM, after vm-bootstrap.sh (it writes to the production database):
    sudo python3 vm-pa5-accounts.py --domain leetkob-awad-k23.japaneast.cloudapp.azure.com

It creates, all with fresh random passwords:
  pa5-admin, pa5-ta, pa5-student1, pa5-student2   -> the walkthrough accounts (criterion 2)
  pa5-load-ta, pa5-load-001 ... pa5-load-080      -> the load test (criterion 4)
and two classes through the public API as pa5-admin:
  "PA5 marking class"   = pa5-ta + pa5-student1 + pa5-student2
  "PA5 load-test class" = pa5-load-ta + the 80 load students
The load class has its own TA so the load lab never appears in the marking TA's queue.

Passwords are written ONCE to --out (default ~/pa5-accounts.json, mode 600) and never
printed. Copy that file off the VM into a folder outside the repository; it feeds ACCESS.md
(zip only, never committed). Refuses to run if any pa5-* account already exists.
"""
import argparse
import http.cookiejar
import json
import os
import pwd
import secrets
import subprocess
import sys
import urllib.request

APP = "/opt/leetkob"
WORKER_ENV = "/etc/leetkob/worker.env"
LOAD_COUNT = 80


def read_env(path):
    env = {}
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line and not line.startswith("#") and "=" in line:
                key, value = line.split("=", 1)
                env[key] = value
    return env


def existing_pa5_accounts():
    out = subprocess.run(
        ["docker", "compose", "--project-name", "leetkob", "-f", f"{APP}/compose.pa3.yaml",
         "exec", "-T", "postgres", "sh", "-c",
         "psql -U \"$POSTGRES_USER\" -d \"$POSTGRES_DB\" -tAc "
         "\"SELECT count(*) FROM users WHERE email LIKE 'pa5-%'\""],
        cwd=APP, check=True, capture_output=True, text=True)
    return int(out.stdout.strip())


def create_user(database_url, email, password, role):
    env = dict(os.environ, DATABASE_URL=database_url, USER_EMAIL=email,
               USER_PASSWORD=password, USER_ROLE=role)
    r = subprocess.run([f"{APP}/bin/create-user"], env=env, capture_output=True, text=True)
    if r.returncode != 0:
        sys.exit(f"create-user failed for {email}: {r.stderr.strip()}")


class Api:
    def __init__(self, base):
        self.base = base
        self.opener = urllib.request.build_opener(
            urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))

    def call(self, method, path, body=None):
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(f"{self.base}/api{path}", data=data, method=method)
        req.add_header("Origin", self.base)
        if data is not None:
            req.add_header("Content-Type", "application/json")
        try:
            with self.opener.open(req, timeout=30) as resp:
                text = resp.read().decode()
                return resp.status, (json.loads(text) if text else None)
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()[:300]


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--domain", required=True)
    p.add_argument("--out", default=None)
    args = p.parse_args()
    if os.geteuid() != 0:
        sys.exit("Run with sudo.")

    owner = os.environ.get("SUDO_USER") or "root"
    home = pwd.getpwnam(owner).pw_dir
    out_path = args.out or os.path.join(home, "pa5-accounts.json")
    if os.path.exists(out_path):
        sys.exit(f"{out_path} already exists; refusing to overwrite it.")

    database_url = read_env(WORKER_ENV)["DATABASE_URL"]
    if existing_pa5_accounts():
        sys.exit("pa5-* accounts already exist; nothing created. Use the file from the first run.")

    def new(email, role):
        return {"email": email, "password": secrets.token_urlsafe(12), "role": role}

    named = {
        "admin": new("pa5-admin@leetkob.test", "admin"),
        "ta": new("pa5-ta@leetkob.test", "ta"),
        "student1": new("pa5-student1@leetkob.test", "student"),
        "student2": new("pa5-student2@leetkob.test", "student"),
        "loadTa": new("pa5-load-ta@leetkob.test", "ta"),
    }
    load = [new(f"pa5-load-{n:03d}@leetkob.test", "student") for n in range(1, LOAD_COUNT + 1)]

    # Write the file first (600), so passwords are never lost if a later step fails.
    base = f"https://{args.domain}"
    result = {"url": base, "accounts": named, "loadStudents": load, "classes": {}}

    def save():
        fd = os.open(out_path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
        with os.fdopen(fd, "w") as f:
            json.dump(result, f, indent=2)
        uid = pwd.getpwnam(owner)
        os.chown(out_path, uid.pw_uid, uid.pw_gid)
    save()

    everyone = list(named.values()) + load
    for i, acc in enumerate(everyone, 1):
        create_user(database_url, acc["email"], acc["password"], acc["role"])
        if i % 20 == 0 or i == len(everyone):
            print(f"created {i}/{len(everyone)} accounts")

    admin = Api(base)
    status, _ = admin.call("POST", "/auth/login",
                           {"email": named["admin"]["email"], "password": named["admin"]["password"]})
    if status != 204:
        sys.exit(f"admin sign-in returned {status}")
    status, people = admin.call("GET", "/people?q=pa5-")
    if status != 200:
        sys.exit(f"/people returned {status}")
    ids = {p["email"]: p["id"] for p in people}
    missing = [a["email"] for a in everyone if a["email"] not in ids]
    if missing:
        sys.exit(f"accounts not visible to admin: {missing[:5]}")

    def make_class(key, name, ta, students):
        status, body = admin.call("POST", "/classes", {
            "name": name, "taId": ids[ta["email"]],
            "studentIds": [ids[s["email"]] for s in students]})
        if status != 201:
            sys.exit(f"creating {name!r} returned {status}: {body}")
        result["classes"][key] = {"name": name, "id": (body or {}).get("id")}
        print(f"class {name!r}: {status}")

    make_class("marking", "PA5 marking class", named["ta"], [named["student1"], named["student2"]])
    make_class("load", "PA5 load-test class", named["loadTa"], load)
    save()

    # Every walkthrough account signs in and has the expected role.
    for key in ("admin", "ta", "student1", "student2", "loadTa"):
        s = Api(base)
        st, _ = s.call("POST", "/auth/login",
                       {"email": named[key]["email"], "password": named[key]["password"]})
        me_status, me = s.call("GET", "/me")
        role = me.get("role") if isinstance(me, dict) else None
        ok = st == 204 and role == named[key]["role"]
        print(f"{'PASS' if ok else 'FAIL'}  {key} signs in as {role}")

    print(f"Done. Passwords are only in {out_path} (mode 600). Copy it off the VM, then delete it here.")


if __name__ == "__main__":
    main()
