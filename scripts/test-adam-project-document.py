"""Run the product configurator and OpenCode 2.4.3 against a fixed local fixture."""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import secrets
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time


HERE = Path(__file__).resolve().parent
TOOL = "adam_propose_document"
OFFER = "Document association requested. Nothing has been selected or saved."
FIXTURE = "Synthetic inventory card. Local demonstration only.\n"
FIXTURE_SHA256 = hashlib.sha256(FIXTURE.encode()).hexdigest()
CORE_SKILLS = {"adam-" + suffix for suffix in (
    "engagement-intake", "scope-handling", "evidence-handling", "hypothesis-handling", "finding-review",
    "http-transport-review", "cookie-attribute-review")}
FOREIGN_SKILL = "operator-note"
MISSING_SKILL = "fixture-missing"
HTTP_ACTION = "Prepare redacted HTTP evidence"
HTTP_PROMPT = "Revisa HttpOnly en la respuesta guardada."
HTTP_FIELD = "R1: Set-Cookie: sid=[redacted]; HttpOnly"


class FixedProvider:
    """Return only scripted tool input or plain text. Never infer."""

    def __init__(self, long):
        self.calls = set()
        self.offered = {}
        self.operator_contract = ""
        self.contract_seen = {}
        self.proposals = {"invalid", "stale", "cancel", "origin", "publish"}
        if long:
            self.proposals.add("expiry")
        self.prompts = self.proposals | {"foreign", "text", "cross", "after"}

    def reply(self, body):
        if any(m["role"] == "user" and HTTP_PROMPT in str(m["content"]) for m in body["messages"]):
            latest = next(m for m in reversed(body["messages"]) if m["role"] == "user")
            return {"content": "Evidence received." if HTTP_FIELD in str(latest["content"]) else HTTP_ACTION}
        if any(t["function"]["name"] == "skill" for t in body.get("tools", [])):
            for sid in CORE_SKILLS | {FOREIGN_SKILL, MISSING_SKILL}:
                if any(m["role"] == "user" and f"Documentary check: {sid}." in str(m["content"])
                       for m in body["messages"]):
                    if any(m["role"] == "tool" for m in body["messages"]):
                        return {"content": "End of documentary check."}
                    return {"tool_calls": [{"index": 0, "id": "fixture-skill", "type": "function",
                                            "function": {"name": "skill", "arguments": json.dumps({"id": sid})}}]}
        messages = [str(m["content"]) for m in body["messages"] if m["role"] == "user"]
        mark = next((name for name in self.prompts
                     if messages and messages[-1].endswith(f"fixture-{name}")), None)
        # Title and other auxiliary requests do not get a tool call.
        if mark is None:
            return {"content": "Fixture title"}
        if mark in {"text", "foreign"}:
            instructions = []
            for message in body["messages"]:
                if message["role"] not in {"system", "developer"}:
                    continue
                content = message["content"]
                if isinstance(content, str):
                    instructions.append(content)
                elif isinstance(content, list):
                    instructions.extend(p.get("text", "") for p in content if isinstance(p, dict))
            self.contract_seen[mark] = bool(self.operator_contract) and any(
                self.operator_contract in " ".join(text.split()) for text in instructions)
        tools = [t["function"]["name"] for t in body.get("tools", [])]
        self.offered[mark] = tools
        if mark == "foreign" and TOOL in tools:
            raise ValueError("proposal offered to a non-Adam identity")
        if mark != "foreign" and sorted(tools) != [TOOL, "skill"]:
            raise ValueError(f"Adam tool policy mismatch: {tools!r}")
        if mark in self.proposals and mark not in self.calls:
            self.calls.add(mark)
            args = '{"document":"from-model","engagement":"from-model","confirm":true}' if mark == "invalid" else "{}"
            return {"tool_calls": [{"index": 0, "id": "fixture-" + mark, "type": "function",
                                    "function": {"name": TOOL, "arguments": args}}]}
        return {"content": f"Result {mark}. " + (OFFER if mark == "text" else "")}


def provider_boundary(requests, state, data):
    artifacts = list(data.glob("adam-ai/projects/*/engagements/demo/evidence/*/artifact"))
    assert len(artifacts) == 1, "Expected exactly one stored artifact"
    artifact = artifacts[0]
    assert artifact.read_text() == FIXTURE, "Stored artifact does not match the fixture"
    transcript = json.dumps(requests)  # Kept in memory only, including on failure.
    with Path("/adam-ai").open("rb") as helper:
        helper_digest = hashlib.file_digest(helper, "sha256").hexdigest()
    return {
        "fixture_text_absent": all(part not in transcript for part in ("Synthetic inventory card", "Local demonstration only")),
        "fixture_digest_absent": FIXTURE_SHA256 not in transcript,
        "helper_digest_absent": helper_digest not in transcript,
        "evidence_id_absent": artifact.parent.name not in transcript,
        "engagement_id_absent": '"demo"' not in transcript and '\\"demo\\"' not in transcript,
        "project_id_absent": artifact.parents[4].name not in transcript,
        "internal_paths_absent": all(path not in transcript for path in (
            str(state), str(data), "adam-ai/projects", "document-operator.json", str(Path.cwd() / "inventory.txt"),
        )),
        "proposal_metadata_absent": "adamDocumentProposal" not in transcript,
    }


def project_catalog(env, requests, text):
    """Inspect the catalog and the actual next provider request after each native tool call."""
    client = runpy.run_path("/host-client.py")
    password = secrets.token_hex(16)
    auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
    paths = ["/api/" + kind + "?location%5Bdirectory%5D=%2Fworkspace" for kind in ("agent", "skill")]
    with client["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(),
                                     {**env, "OPENCODE_PASSWORD": password}) as proc:
        get = client["fixture_request"](client["read_address"](proc), auth)
        end = time.monotonic() + 15
        while time.monotonic() < end:
            agents, skills = [{entry["id"]: entry for entry in get(path)["data"]} for path in paths]
            if {k for k in agents if k.startswith("adam-")} == {"adam-orchestrator"} and (
                agents["adam-orchestrator"]["mode"] == "primary" and FOREIGN_SKILL in skills and
                {k for k in skills if k.startswith("adam-")} == CORE_SKILLS and all(
                    Path(skills[k]["path"]) == Path.cwd() / ".opencode/skills" / k / "SKILL.md" for k in CORE_SKILLS)
            ):
                break
            time.sleep(.2)
        else:
            raise AssertionError("Project catalog did not match the installed agent and skills")
        assert MISSING_SKILL not in skills
        bodies = {k: Path(skills[k]["path"]).read_text().split("\n---\n", 1)[1].strip()
                  for k in CORE_SKILLS | {FOREIGN_SKILL}}
        rows = {}
        for k in sorted(CORE_SKILLS | {FOREIGN_SKILL, MISSING_SKILL}):
            at = len(requests)
            question = f"Documentary check: {k}."
            session = get("/api/session", {"agent": "adam-orchestrator", "location": {"directory": "/workspace"},
                                           "model": {"providerID": "fixture", "id": "parent"}})["data"]
            assert session["agent"] == "adam-orchestrator"
            sid = session["id"]
            get(f"/api/session/{sid}/prompt", {"text": question})
            get(f"/api/experimental/session/{sid}/wait", {}, timeout=25)
            turns = [r for r in requests[at:] if r.get("tools") and any(
                m["role"] == "user" and question in text(m["content"]) for m in r["messages"])]
            assert len(turns) == 2, k
            for r in turns:
                assert sorted(t["function"]["name"] for t in r["tools"]) == [TOOL, "skill"]
            initial = "\n".join(text(m["content"]) for m in turns[0]["messages"])
            catalog = re.search(r"<available_skills>(.*?)</available_skills>", initial, re.S)
            assert catalog and set(re.findall(r"<id>([^<]+)</id>", catalog[1])) == CORE_SKILLS
            assert not any(b in initial for b in bodies.values()), k
            messages = turns[1]["messages"]
            calls = [c for m in messages if m["role"] == "assistant" for c in m.get("tool_calls", [])]
            assert len(calls) == 1 and calls[0]["function"]["name"] == "skill"
            assert json.loads(calls[0]["function"]["arguments"]) == {"id": k}
            results = [m for m in messages if m["role"] == "tool"]
            assert len(results) == 1 and results[0]["tool_call_id"] == calls[0]["id"]
            result = text(results[0]["content"])
            delivered = {name for name, body in bodies.items() if body in result}
            remaining = "\n".join(text(m.get("content")) for m in messages if m["role"] != "tool")
            assert not any(b in remaining for b in bodies.values()), k
            if k in CORE_SKILLS:
                assert delivered == {k}, (k, delivered)
                rows[k] = "requested body delivered"
            else:
                error = json.loads(result)
                assert not delivered and error["content"] == []
                expected = "permission.rejected" if k == FOREIGN_SKILL else "tool.execution"
                assert error["error"]["type"] == expected
                rows[k] = expected
        Path("/out/skill-result.json").write_text(json.dumps(rows, indent=2) + "\n")
        return True


def helper(project, request, decision=None):
    env = {key: os.environ[key] for key in ("HOME", "XDG_STATE_HOME", "XDG_DATA_HOME")}
    with subprocess.Popen(["/adam-ai", "--document-helper"], cwd=project, env=env, text=True,
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as proc:
        if decision:
            proc.stdin.write(request + "\n")
            proc.stdin.flush()
            assert json.loads(proc.stdout.readline())["status"] == "review"
            request = decision
        out, err = proc.communicate(request + "\n", timeout=20)
    assert not err, "Unexpected helper diagnostic"
    return proc.returncode, json.loads(out)


def scope_dir(data, project):
    key = hashlib.sha256(str(project).encode()).hexdigest()
    return data / "adam-ai" / "projects" / key


def memory_db(data, project):
    return scope_dir(data, project) / "adam-evidence-memory-v1/demo/data/engram.db"


def export_reference(database, evidence):
    args = ["/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
            "--proc", "/proc", "--dev", "/dev", "--dir", "/run", "--chdir", "/run",
            "--ro-bind", "/adam-engram", "/adam-engram", "--bind", str(database.parent), "/data",
            "--setenv", "HOME", "/run", "--setenv", "ENGRAM_DATA_DIR", "/data",
            "--setenv", "ENGRAM_NO_UPDATE_CHECK", "1", "--", "/adam-engram"]
    assert subprocess.check_output(args + ["version"], text=True, timeout=7).strip().endswith("3.7.2")
    with tempfile.TemporaryFile(dir="/tmp") as stream:
        subprocess.run(args + ["export", "/proc/self/fd/0", "--project", "adam-evidence-demo"],
                       stdin=stream, stdout=subprocess.DEVNULL, check=True, timeout=7)
        stream.seek(0)
        snap = json.loads(stream.read(1 << 20))
    assert snap["version"] == "0.2.0" and snap["prompts"] in ([], None)
    assert len(snap["observations"]) == 1
    obs = snap["observations"][0]
    assert obs["title"] == "Adam AI evidence reference " + evidence and obs["project"] == "adam-evidence-demo"
    assert json.loads(obs["content"]) == {
        "schema": 1, "engagement_id": "demo", "evidence_id": evidence, "sha256": FIXTURE_SHA256,
        "context": "Manual reference to a verified managed evidence copy.",
    }


def inside(long, references, http_draft=False):
    if references:
        signal.alarm(145)
    assert Path.cwd() == Path("/workspace") and os.environ["HOME"] == "/fixture-home"
    assert {row.split(":")[0].strip() for row in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    assert subprocess.check_output(["/opencode", "--version"], text=True).strip() == "opencode v2.4.3"
    lib = runpy.run_path("/loopback.py")
    out = Path("/out")
    ready = False
    if references:
        paths = ("/", "/usr", "/usr/bin", "/usr/bin/bwrap", "/adam-engram")
        probe = subprocess.run([
            "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
            "--ro-bind", "/adam-engram", "/adam-engram", "--", "/adam-engram", "version",
        ], text=True, capture_output=True, timeout=7)
        ready = probe.returncode == 0 and probe.stdout.strip().endswith("3.7.2")
        (out / "sandbox-prerequisites.json").write_text(json.dumps({
            "effective_uid": os.geteuid(),
            "mount_owners": {path: Path(path).stat().st_uid for path in paths},
            "native_ready": ready, "exit": probe.returncode, "diagnostic": probe.stderr.strip(),
        }) + "\n")
    config = Path("opencode.json")
    state = Path(os.environ["XDG_STATE_HOME"])
    data = Path(os.environ["XDG_DATA_HOME"])
    fixed = FixedProvider(long)
    old = Path("/previous").is_file()
    Path("inventory.txt").write_text(FIXTURE)
    foreign = Path(".opencode/skills", FOREIGN_SKILL, "SKILL.md")
    foreign.parent.mkdir(parents=True)
    foreign.write_text("---\nname: operator-note\ndescription: Operator-only fixture\n---\n\nPrivate fixture note.\n")
    def identity(path):
        st = path.stat()
        return st.st_ino, st.st_mode, path.read_bytes()

    with lib["local_provider"](review_script=fixed, max_requests=65) as (endpoint, requests, failures):
        config.write_text(json.dumps({
            "default_agent": "operator-control",
            "agents": {"operator-control": {"mode": "primary", "description": "Fixture operator",
                                             "permissions": [{"action": "*", "resource": "*", "effect": "deny"}]}},
            "model": "fixture/parent",
            "providers": lib["fixture_provider_config"](endpoint),
        }))
        before = config.read_bytes()
        foreign_before = identity(foreign), identity(config)
        agent = Path(".opencode/agents/adam-orchestrator.md")
        binary = "/adam-ai"
        if old and http_draft:
            binary = "/fixture-home/adam-ai"
            shutil.copyfile("/previous", binary)
            os.chmod(binary, 0o700)
            subprocess.run([binary], check=True)
            prior_agent = agent.read_bytes()
            shutil.copyfile("/adam-ai", binary)
        elif old:
            cases = [[], ["preview"], ["install"]]  # Help and release version intentionally change.
            for args in cases:
                before_cli, after_cli = (subprocess.run([exe, *args], stdin=subprocess.DEVNULL, capture_output=True)
                                         for exe in ("/previous", "/adam-ai"))
                assert (before_cli.returncode, before_cli.stdout, before_cli.stderr) == (
                    after_cli.returncode, after_cli.stdout, after_cli.stderr), args
            (out / "passive-differential.txt").write_text("Exact exit, stdout and stderr matched the previous configurator: "
                                                         + json.dumps(cases) + "\n")
            if not references:
                subprocess.run(["/previous"], check=True)
                assert agent.is_file() and TOOL not in agent.read_text()
                assert not Path(".opencode/plugins/adam-document").exists()
                (out / "old-verified.txt").write_text("Previous configurator installed deny-all Adam without an adapter.\n")
        subprocess.run([binary], check=True)
        if http_draft:
            if old:
                assert agent.read_bytes() == prior_agent
            env = {**os.environ, "MODELS_DEV_API_URL": endpoint + "/catalog/api.json"}
            slot = scope_dir(state, Path.cwd()) / "selected-response.http"
            fixture = Path.home() / "original.http"
            fixture.write_bytes(b"HTTP/1.1 200 OK\r\nSet-Cookie: sid=SECRET_COOKIE; HttpOnly\r\n"
                                b"X-Private: SECRET_HEADER\r\n\r\nSECRET_BODY")
            slot.symlink_to(fixture)
            def record_count():
                (out / "calls.tmp").write_text(str(len(requests)))
                (out / "calls.tmp").replace(out / "calls")
            stop = threading.Event()
            def monitor():
                while not stop.is_set():
                    if slot.is_symlink() and (out / "use-regular-file").exists():
                        slot.unlink()
                        slot.write_bytes(fixture.read_bytes())
                    record_count()
                    stop.wait(.04)
            observer = threading.Thread(target=monitor)
            observer.start()
            try:
                subprocess.run(["/opencode", "--standalone"], env=env, check=True)
            finally:
                stop.set()
                observer.join()
            transcript = json.dumps(requests, ensure_ascii=False)
            assert all(x not in transcript for x in ("SECRET_COOKIE", "SECRET_HEADER", "SECRET_BODY", str(slot)))
            assert any(m["role"] == "user" and "Draft: " + HTTP_FIELD in lib["message_text"](m["content"])
                       for r in requests for m in r["messages"])
            assert not failures and config.read_bytes() == before
            assert slot.read_bytes() == fixture.read_bytes()
            return
        if references:
            subprocess.run(["/adam-ai"], check=True)  # Cancel once, then enable in the installed project.
        assert TOOL in agent.read_text() and config.read_bytes() == before
        _, heading, contract = agent.read_text().partition("## Working with the operator")
        fixed.operator_contract = " ".join((heading + contract).split())
        Path(".opencode/plugins/zz-fixture-document-observer.ts").write_text("""\
import { Plugin } from "@opencode/plugin"
import { appendFileSync } from "node:fs"
export default Plugin.define({id:"fixture.document-observer",async setup(ctx) {
  await ctx.tool.hook("execute.after", c => {
    if(c.tool !== "adam_propose_document") return
    appendFileSync("/out/server-observed.jsonl", JSON.stringify({
      completed:c.status==="completed",
      proposal:c.status==="completed" && Object.hasOwn(c.result.metadata??{}, "adamDocumentProposal"),
      rejectedArguments:c.status==="error" && c.error.message.includes("takes no arguments")
    })+"\\n")
  })
}})
""")
        stop = threading.Event()

        def sample():
            while not stop.is_set():
                drafts = len(list(state.glob("adam-ai/projects/*/engagements/demo.json")))
                artifacts = len(list(data.glob("adam-ai/projects/*/engagements/demo/evidence/*/artifact")))
                sample = {"no_draft": drafts == 0, "one_draft": drafts == 1,
                          "no_artifact": artifacts == 0, "one_artifact": artifacts == 1}
                if references:
                    sample["stores"] = len(list(data.glob("adam-ai/projects/*/adam-evidence-memory-v1/demo/data/engram.db")))
                target = out / "state.next"
                target.write_text(json.dumps(sample))
                target.replace(out / "state.json")
                stop.wait(.10)

        observer = threading.Thread(target=sample, daemon=True)
        observer.start()
        env = {**os.environ, "MODELS_DEV_API_URL": endpoint + "/catalog/api.json"}
        try:
            subprocess.run(["/opencode", "--standalone"], env=env, check=True)
            (out / "reopening.txt").write_text("First host exited; reopening its last session.\n")
            subprocess.run(["/opencode", "--standalone", "--continue"], env=env, check=True)
            assert config.read_bytes() == before and Path("inventory.txt").read_text() == FIXTURE
            assert not failures, "The fixed provider refused a request"
            assert set(fixed.offered) == fixed.prompts and fixed.calls == fixed.proposals, "Unexpected fixture interactions"
            observed = [json.loads(line) for line in (out / "server-observed.jsonl").read_text().splitlines()]
            rejected = {"completed": False, "proposal": False, "rejectedArguments": True}
            completed = {"completed": True, "proposal": True, "rejectedArguments": False}
            assert observed == [rejected] + [completed] * (len(fixed.proposals) - 1), "Unexpected proposal outcomes"
            checks = provider_boundary(requests, state, data)
            checks["contract_only_for_selected_adam"] = fixed.contract_seen == {"text": True, "foreign": False}
            checks["project_catalog_one_primary_seven_skills"] = project_catalog(env, requests, lib["message_text"])
            assert not failures and (identity(foreign), identity(config)) == foreign_before
            (out / "host-result.json").write_text(json.dumps(checks) + "\n")
            assert all(checks.values()), checks
            if ready:
                assert config.read_bytes() == before
                reference_roundtrip(data, out, env)
            elif references:
                assert helper(Path.cwd(), "locate") == (0, {"status": "references-unavailable"})
                assert not memory_db(data, Path.cwd()).exists()
                subprocess.run(["/adam-ai"], check=True)  # Disable after the unavailable store.
                assert helper(Path.cwd(), "locate") == (0, {"status": "references-off"})
            subprocess.run(["/adam-ai"], check=True)
            assert not agent.exists() and not Path(".opencode/plugins/adam-document").exists()
            assert config.read_bytes() == before and Path("inventory.txt").read_text() == FIXTURE
            assert (identity(foreign), identity(config)) == foreign_before
            assert len(list(scope_dir(data, Path.cwd()).glob("engagements/demo/evidence/*/artifact"))) == 1
            (out / "withdrawal.txt").write_text("Withdrawal preserved the project, draft, and one verified artifact.\n")
        finally:
            stop.set()
            observer.join()


def reference_roundtrip(data, out, env):
    a = Path.cwd()
    b = Path("/workspace-b")
    b.mkdir()
    (b / "inventory.txt").write_text(FIXTURE)
    copy = next(scope_dir(data, a).glob("engagements/demo/evidence/*/artifact"))
    a_db, b_db = memory_db(data, a), memory_db(data, b)
    export_reference(a_db, copy.parent.name)
    copy.write_text("Modified synthetic copy.\n")
    assert helper(a, "locate") == (0, {"status": "no-intact-references"})
    code, rejected = helper(a, "verify " + copy.parent.name)
    assert code == 1 and rejected == {"status": "unverified", "integrity": "modified"}
    copy.write_text(FIXTURE)
    a_bytes = a_db.read_bytes()

    subprocess.run(["/adam-ai"], cwd=b, check=True)  # Install B without enabling references.
    assert helper(b, "initialize-demo") == (0, {"status": "draft-ready"})
    code, earlier = helper(b, "select inventory demo", "confirm")
    assert code == 0 and earlier["status"] == "verified" and "references" not in earlier
    assert helper(b, "locate") == (0, {"status": "references-off"}) and not b_db.exists()
    subprocess.run(["/adam-ai"], cwd=b, check=True)  # Approve B's policy.
    assert helper(b, "locate") == (0, {"status": "no-intact-references"}) and not b_db.exists()
    code, registered = helper(b, "select inventory demo", "confirm")
    assert code == 0 and registered["references"] == "confirmed"
    assert a_db.stat().st_ino != b_db.stat().st_ino and a_db.read_bytes() == a_bytes
    export_reference(b_db, registered["receipt"]["EvidenceID"])
    assert helper(b, "locate") == (0, {"status": "located", "matches": [registered["receipt"]]})
    assert earlier["receipt"]["EvidenceID"] != registered["receipt"]["EvidenceID"]

    subprocess.run(["/adam-ai"], check=True)  # Disable A's policy.
    assert helper(a, "locate") == (0, {"status": "references-off"})
    assert a_db.read_bytes() == a_bytes and copy.read_text() == FIXTURE
    (out / "disabled-reopen.txt").write_text("Reopen A with its reference policy disabled.\n")
    subprocess.run(["/opencode", "--standalone", "--continue"], env=env, check=True)
    assert a_db.read_bytes() == a_bytes and copy.read_text() == FIXTURE
    (out / "reference-result.json").write_text(json.dumps({
        "native_references_only": True, "modified_copy_rejected": True,
        "separate_project_databases": True, "no_retroactive_registration": True,
        "disable_preserved_local_copy_and_references": True,
    }) + "\n")


def outside(opencode, adam, out, previous=None, *, long=False, references=False, http_draft=False):
    if http_draft:
        os.umask(0o077)
    import gi
    gi.require_version("Gtk", "3.0")
    gi.require_version("Gdk", "3.0")
    gi.require_version("Vte", "2.91")
    from gi.repository import GLib, Gtk, Vte

    cmd = ["/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--clearenv",
           "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
           "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
           "--dir", "/fixture-home", "--dir", "/workspace", "--ro-bind", str(opencode), "/opencode",
           "--ro-bind", str(adam), "/adam-ai", "--ro-bind", str(Path(__file__).resolve()), "/driver.py",
           "--ro-bind", str(HERE / "test-opencode-v2-host.py"), "/host-client.py",
           "--ro-bind", str(HERE / "opencode_v2_loopback.py"), "/loopback.py", "--bind", str(out), "/out",
           "--chdir", "/workspace", "--setenv", "HOME", "/fixture-home",
           "--setenv", "XDG_STATE_HOME", "/fixture-home/state", "--setenv", "XDG_DATA_HOME", "/fixture-home/data",
           "--setenv", "XDG_CONFIG_HOME", "/fixture-home/config", "--setenv", "XDG_CACHE_HOME", "/fixture-home/cache",
           "--setenv", "PATH", "/usr/bin:/bin", "--setenv", "TERM", "xterm-256color", "--setenv", "LANG", "C.UTF-8"]
    if previous:
        cmd += ["--ro-bind", str(previous), "/previous"]
    if references:
        distribution = Path("/home/linuxbrew/.linuxbrew/bin/engram").resolve(strict=True)
        cmd += ["--ro-bind", str(distribution), "/adam-engram"]
    cmd += ["--", "/usr/bin/python3", "-IB", "/driver.py", "--inside"]
    if long:
        cmd.append("--long")
    if http_draft:
        cmd.append("--http-draft")
    if references:
        cmd.append("--references")

    # Snapshot the PTY widget, not an X11 parent window that may contain
    # only decorations even when VTE's text buffer has been updated.
    win, term = Gtk.OffscreenWindow(), Vte.Terminal()
    term.set_scrollback_lines(0)
    term.set_size(118, 44)
    term.set_size_request(118 * term.get_char_width() + 4, 44 * term.get_char_height() + 4)
    win.add(term)
    win.show_all()
    paints = 0
    approval_pixels = None

    def painted(*_):
        nonlocal paints
        paints += 1

    win.connect("damage-event", painted)
    exits = []
    term.connect("child-exited", lambda _, status: exits.append(status))
    term.spawn_sync(Vte.PtyFlags.DEFAULT, "/", cmd, ["TERM=xterm-256color", "PATH=/usr/bin:/bin"],
                    GLib.SpawnFlags.DEFAULT, None, None, None)

    def screen():
        return (term.get_text_format(Vte.Format.TEXT) or "").rstrip()

    def pump():
        while Gtk.events_pending():
            Gtk.main_iteration_do(False)

    def wait(text, seconds=15):
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            pump()
            if text.casefold() in screen().casefold():
                return
            time.sleep(.035)
        raise AssertionError(f"terminal did not show {text!r}")

    def send(keys, text=None):
        term.feed_child(keys.encode())
        if text:
            wait(text)
        else:
            time.sleep(.18)
            pump()

    def capture(name):
        nonlocal approval_pixels
        previous = paints
        term.queue_draw()
        end = time.monotonic() + 2
        while paints == previous and time.monotonic() < end:
            pump()
            time.sleep(.01)
        assert paints != previous, "Terminal snapshot did not repaint"
        image = win.get_pixbuf()
        assert image and image.savev(str(out / (name + ".png")), "png", [], [])
        if name == "03-approval":
            approval_pixels = image.get_pixels()
        if name == "04-receipt":
            pixels = image.get_pixels()
            assert approval_pixels is not None and len(pixels) == len(approval_pixels)
            band = image.get_rowstride() * term.get_char_height()
            changed = sum(pixels[i:i+band] != approval_pixels[i:i+band] for i in range(0, len(pixels), band))
            assert changed >= 3, "Approval and receipt screenshots differ by less than three text rows"

    def configure(*, toggle=None, cancel_first=False, prior=False):
        wait("Configure ecosystem")
        for cancel in ([True, False] if cancel_first else [False]):
            send("1", "Select compatible host")
            if prior:
                send("\r", "To choose a different project")
            else:
                send("\r", "Select installation destination")
                send("p", "To choose a different project")
            send("\r", "Common model:")
            if toggle:
                wait("Engram references: " + ("OFF" if toggle == "ON" else "ON"))
                send("e", "Engram references: " + toggle)
            if not cancel:
                break
            send("\r", "Installation Plan")
            send("\r", "Human approval")
            send("n", "Nothing changed.")
            send("b", "Configure ecosystem")
        send("\r", "Installation Plan")
        send("\r", "Human approval")
        send("y", "Installation complete")
        send("q")

    def palette(entry, opened):
        send("\x10")
        try:
            wait("Search", 2)
        except AssertionError:
            send("\x10", "Search")
        send(entry, entry)
        send("\r", opened)

    def check(drafts, artifacts):
        time.sleep(.18)
        actual = json.loads((out / "state.json").read_text())
        if references:
            assert actual.pop("stores") == (artifacts if native_ready else 0)
        assert actual == {"no_draft": drafts == 0, "one_draft": drafts == 1,
                          "no_artifact": artifacts == 0, "one_artifact": artifacts == 1}, actual

    def select_adam():
        palette("Switch agent", "Search agents")
        send("adam-orchestrator", "Adam-Orchestrator")
        send("\r", "Adam-Orchestrator")

    def local_receipt():
        rows = screen().splitlines()
        selection = "Inventory (inventory.txt) → demo (draft)"
        start = next((i for i, line in enumerate(rows) if selection in line), None)
        assert start is not None, "Missing receipt selection"
        column = rows[start].index(selection)
        # VTE wraps digest fields inside the dialog; discard the session
        # view to the left and compare the reassembled receipt in memory.
        dialog = "\n".join(line[column:].strip() for line in rows[start + 1:])
        match = re.search(r"Project:(.*?)Evidence:(.*?)Size:(.*?)SHA-256:(.*?)Local integrity: intact", dialog, re.S)
        assert match is not None, "Missing receipt fields"
        fields = dict(zip(("Project", "Evidence", "Size", "SHA-256"), match.groups()))
        fields["Size"] = " ".join(fields["Size"].split())
        for label, length in (("Project", 64), ("Evidence", 32), ("SHA-256", 64)):
            fields[label] = "".join(fields[label].split())
            assert re.fullmatch(f"[0-9a-f]{{{length}}}", fields[label]), f"Invalid receipt field: {label}"
        assert fields["Size"] == f"{len(FIXTURE.encode())} bytes" and fields["SHA-256"] == FIXTURE_SHA256, "Wrong fixture receipt"
        return fields

    def review():
        palette("Associate Adam document", "Select synthetic document")
        send("\r", "Select engagement")
        send("\r", "Confirm one document association?")
        check(1, 0)

    def unavailable():
        palette("Associate Adam document", "No live Adam proposal in this session.")
        send("\x1b")

    try:
        if previous and not references:
            configure(prior=True)
        configure()
        if http_draft:
            wait("operator-control")
            select_adam()
            send(HTTP_PROMPT + "\r", HTTP_ACTION)
            send("Draft: ")
            before = (out / "calls").read_bytes()
            palette(HTTP_ACTION, "Local response export")
            send("\x1b")
            wait("Draft:")
            assert HTTP_FIELD not in screen()
            palette(HTTP_ACTION, "Local response export")
            send("\r", "Evidence ID")
            send("R1\r", "Cookie name")
            send("sid\r", "Evidence unavailable")
            assert HTTP_FIELD not in screen()
            send("\x1b")
            (out / "use-regular-file").touch()
            palette(HTTP_ACTION, "Local response export")
            send("\r", "Evidence ID")
            send("R1\r", "Cookie name")
            send("sid\r", "Redacted HTTP evidence")
            wait(HTTP_FIELD)
            excerpt = re.search(re.escape(HTTP_FIELD), screen()).group(0)
            assert not any(secret in screen() for secret in ("SECRET_COOKIE", "SECRET_HEADER", "SECRET_BODY"))
            send("\x1b")
            # Emulate the operator pasting only the displayed line.
            send("\x1b[200~" + excerpt + "\x1b[201~", "Draft: " + HTTP_FIELD)
            assert (out / "calls").read_bytes() == before, "Local preview or paste contacted the provider"
            send("\r", "Evidence received.")
            palette("Exit", None)
            for _ in range(120):
                pump()
                if exits:
                    break
                time.sleep(.05)
            assert exits == [0], exits
            print("Native TUI: cancel, local redacted preview, operator paste and explicit send verified.")
            return
        native_ready = False
        if references:
            native_ready = json.loads((out / "sandbox-prerequisites.json").read_text())["native_ready"]
            configure(toggle="ON", cancel_first=True)
        wait("operator-control")
        capture("01-default")
        send("fixture-foreign\r", "Result foreign.")
        select_adam()
        send("fixture-text\r", "Result text.")
        unavailable()
        check(0, 0)
        send("fixture-invalid\r", "Result invalid.")
        unavailable()
        check(0, 0)
        palette("Initialize Adam demo draft", "Initialize synthetic demo draft?")
        send("\r", "demo draft is ready")
        send("\x1b")
        check(1, 0)
        send("fixture-stale\r", "Result stale.")
        palette("New session", "Ask anything")
        palette("Switch session", "Search sessions in workspace")
        wait("Today")
        send("\r", "Result stale.")
        unavailable()
        capture("02-session-change")
        check(1, 0)
        send("fixture-cancel\r", "Result cancel.")
        check(1, 0)
        review()
        capture("02-cancel")
        send("\x1b")
        unavailable()
        check(1, 0)
        if long:
            send("fixture-expiry\r", "Result expiry.")
            deadline = time.monotonic() + 125
            review()
            while time.monotonic() < deadline:
                assert not exits, "Host exited while waiting for the displayed approval to expire"
                pump()
                time.sleep(.1)
            pump()
            assert "Confirm one document association?" not in screen(), "Approval dialog survived its deadline"
            send("\r")
            check(1, 0)
            unavailable()
            capture("02-expired")
        send("fixture-origin\r", "Result origin.")
        palette("New session", "Ask anything")
        select_adam()
        send("fixture-cross\r", "Result cross.")
        unavailable()
        check(1, 0)
        send("fixture-publish\r", "Result publish.")
        check(1, 0)
        review()
        capture("03-approval")
        send("\r", "Local integrity: intact")
        if references:
            wait("Engram reference: " + ("confirmed" if native_ready else "not confirmed"))
        capture("04-receipt")
        receipt = local_receipt()
        check(1, 1)
        send("\x1b")
        unavailable()
        palette("Exit", None)
        end = time.monotonic() + 15
        while not (out / "reopening.txt").is_file() and time.monotonic() < end:
            pump()
            time.sleep(.05)
        assert (out / "reopening.txt").is_file(), "First host did not exit"
        wait("Result publish.")
        unavailable()
        if native_ready:
            palette("Verify Adam document receipt", "Local integrity: intact")
        else:
            palette("Verify Adam document receipt", "Enter the Evidence ID")
            send(receipt["Evidence"] + "\r", "Local integrity: intact")
        assert local_receipt() == receipt, "Reopened receipt differs from the confirmed receipt"
        capture("05-reopened")
        check(1, 1)
        send("\x1b")
        send("fixture-after\r", "Result after.")
        palette("Exit", "Configure ecosystem")
        if native_ready:
            configure()
            configure(toggle="ON")
            configure(toggle="OFF")
            wait("Result after.")
            palette("Verify Adam document receipt", "Enter the Evidence ID")
            send(receipt["Evidence"] + "\r", "Local integrity: intact")
            assert local_receipt() == receipt
            capture("06-disabled-local")
            send("\x1b")
            palette("Exit", "Configure ecosystem")
        elif references:
            configure(toggle="OFF")
            wait("Configure ecosystem")
        send("2", "Select compatible host")
        send("\r", "Select installation destination")
        send("p", "To choose a different project")
        send("\r", "All required managed files verified.")
        send("r", "Removal Plan")
        send("\r", "Human approval")
        send("y", "Removal complete")
        send("q")
        for _ in range(100):
            pump()
            if exits:
                break
            time.sleep(.05)
        assert exits == [0] and (out / "withdrawal.txt").is_file(), f"Withdrawal did not succeed: {exits!r}"
        checks = {"same_session_required": True, "cancellation_wrote_nothing": True,
                  "same_receipt_after_reopen": True, "withdrawal_preserved_artifact": True}
        if long:
            checks["displayed_approval_expired_without_writing"] = True
        (out / "operator-result.json").write_text(json.dumps(checks) + "\n")
        print("Verified installation, inert proposal, cancellation, confirmation, reopen and withdrawal.")
        if references and not native_ready:
            raise AssertionError("Native project Engram was unavailable; verified local fallback, not native readback. "
                                 "See sandbox-prerequisites.json.")
    except BaseException:
        capture("failure")
        raise
    finally:
        win.destroy()
        pump()


if __name__ == "__main__":
    if sys.argv[1:2] == ["--inside"]:
        inside(long="--long" in sys.argv, references="--references" in sys.argv, http_draft="--http-draft" in sys.argv)
    else:
        parser = argparse.ArgumentParser(description=__doc__)
        parser.add_argument("--long", action="store_true", help="also wait 125 seconds for a displayed approval to expire")
        parser.add_argument("--references", action="store_true", help="exercise the project policy with the supplied Linuxbrew Engram")
        parser.add_argument("--http-draft", action="store_true", help="only exercise the redacted HTTP draft; no document association")
        parser.add_argument("opencode", type=Path)
        parser.add_argument("adam", type=Path)
        parser.add_argument("output", type=Path, help="existing private output directory")
        parser.add_argument("previous", type=Path, nargs="?")
        args = parser.parse_args()
        outside(args.opencode.resolve(strict=True), args.adam.resolve(strict=True), args.output.resolve(strict=True),
                 args.previous.resolve(strict=True) if args.previous else None, long=args.long, references=args.references,
                 http_draft=args.http_draft)
