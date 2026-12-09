"""Run only inside the disposable U7 host namespace; never resume a session."""

import base64
from contextlib import contextmanager
import http.client
import json
import os
from pathlib import Path
import re
import runpy
import secrets
import subprocess
import sys
import time


ROLES = {"adam-orchestrator": "primary", "adam-analyst": "subagent", "adam-reviewer": "subagent"}
INTERNALS = {item for item, mode in ROLES.items() if mode == "subagent"}
SKILLS = {"adam-engagement-intake", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review"}
QUERY = "?location%5Bdirectory%5D=%2Fworkspace"
DENIED_ACTIONS = ("shell", "read", "patch", "glob", "grep", "webfetch", "websearch", "subagent", "execute", "skill", "u7-unlisted")
SAFE_ID = re.compile(r"[A-Za-z0-9][A-Za-z0-9._-]*")
SAFE_REF = re.compile(rf"{SAFE_ID.pattern}/{SAFE_ID.pattern}(#{SAFE_ID.pattern})?")


def require(ok, message):
    if not ok:
        raise ValueError(message)


class HostNotReady(Exception):
    pass


def safe_id(value):
    return isinstance(value, str) and SAFE_ID.fullmatch(value) is not None


def model_refs(data, providers):
    refs = set()
    for model in data:
        provider, name = model["providerID"], model["id"]
        if model["enabled"] is not True or not (safe_id(provider) and safe_id(name)) or provider not in providers:
            continue
        base = provider + "/" + name
        if len(base) > 128:
            continue
        refs.add(base)
        for variant in model["variants"]:
            name = variant["id"]
            if safe_id(name) and len(base) + 1 + len(name) <= 128:
                refs.add(base + "#" + name)
    return sorted(refs)


def model_identity(ref):
    require(isinstance(ref, dict) and set(ref) in ({"providerID", "id"}, {"providerID", "id", "variant"}) and
            all(safe_id(value) for value in ref.values()), "invalid model identity")
    base = ref["providerID"] + "/" + ref["id"]
    return base + "#" + ref["variant"] if "variant" in ref else base


def parse_ref(ref):
    provider, _, model = ref.partition("/")
    name, _, variant = model.partition("#")
    return {"providerID": provider, "id": name, **({"variant": variant} if variant else {})}


@contextmanager
def model_fixture():
    # This is a disposable lab catalog. It is never an Adam routing default.
    fixture = runpy.run_path("/fixture.py")
    with fixture["local_provider"](max_requests=0) as (url, requests, failures):
        providers = fixture["fixture_provider_config"](url)
        models = providers["fixture"]["models"]
        models["child"]["variants"] = [{"id": "u7-effort", "body": {"fixture_effort": "u7-effort"}}]
        models["not-enabled"] = {**models["parent"], "disabled": True}
        try:
            yield {"providers": providers, "model": "fixture/parent"}, url + "/catalog/api.json"
        finally:
            require(not requests and not failures, "unexpected fixture provider activity")


@contextmanager
def native_host(catalog_url):
    password = secrets.token_hex(24)
    authorization = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
    proc = subprocess.Popen(["/opencode", "serve", "--hostname", "127.0.0.1", "--port", "43817"],
                            stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                            env={**os.environ, "OPENCODE_PASSWORD": password, "MODELS_DEV_API_URL": catalog_url})

    def call(method, path, body=None):
        con = http.client.HTTPConnection("127.0.0.1", 43817, timeout=4)
        try:
            con.request(method, path, None if body is None else json.dumps(body),
                        headers={"Authorization": authorization, "Content-Type": "application/json"})
            resp = con.getresponse()
            if resp.status == 503:
                raise HostNotReady("host service unavailable")
            require(resp.status == 200, f"host {method} returned {resp.status}")
            data = resp.read(8 * 1024 * 1024 + 1)
            require(len(data) <= 8 * 1024 * 1024, "host response exceeds probe limit")
            return json.loads(data)
        finally:
            con.close()

    try:
        yield proc, call
    finally:
        proc.terminate()
        try:
            proc.wait(3)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def projection_request(req):
    require(isinstance(req, dict), "unsupported resource request")
    operation = req.get("operation")
    if operation == "catalog":
        require(set(req) <= {"operation", "request"}, "unsupported catalog request")
        return "", "", ""
    require(set(req) <= {"operation", "id", "content", "packet", "route", "request"} and
            ("operation" not in req or operation == "deliver"), "unsupported resource request")
    item, content, packet = req.get("id"), req.get("content"), req.get("packet", "")
    require(isinstance(item, str) and (item in ROLES or item in SKILLS) and
            isinstance(content, str) and len(content) < 65536, "unsupported resource")
    require(isinstance(packet, str) and len(packet) <= 65536, "unsupported input")
    if operation == "deliver":
        # The inherited channel's sender checks approval and resolves the route.
        # Packet text alone cannot opt a diagnostic into private delivery.
        require(item in INTERNALS and bool(content) and bool(packet), "private delivery required")
        route = req.get("route")
        require(isinstance(route, str) and len(route) <= 128 and
                (not route or SAFE_REF.fullmatch(route)), "unsupported route")
        payload = json.loads(packet)
        require(isinstance(payload, dict) and payload.get("role") == item, "packet role mismatch")
        require(payload.get("schema") == "adam-agent-context/v1", "unsupported packet schema")
    else:
        require(item not in INTERNALS or not content, "private delivery required")
        require("packet" not in req and "route" not in req, "unsupported input")
    return item, content, packet


def verify(projection, route, version, proc, call, control, providers):
    item, content, packet = projection
    role = item in ROLES

    def discover():
        agents = {x["id"]: x for x in call("GET", "/api/agent" + QUERY)["data"]}
        skills = {x["id"]: x for x in call("GET", "/api/skill" + QUERY)["data"]}
        listing = agents if role else skills
        if control not in agents or control not in skills or (content and item not in listing):
            raise HostNotReady("resources not yet discovered")
        require(agents.keys() & INTERNALS == ({item} if packet else set()), "private role projection mismatch")
        return listing

    listing = wait_for_host(proc, discover)
    if not item:
        return {"host": version, "catalog": model_refs(call("GET", "/api/model" + QUERY)["data"], providers)}
    require((item in listing) == bool(content), "resource presence mismatch")
    report = dict(host=version, discovered=item in listing, configured=False, denied=False, queued=False, modelRun=False)
    if not content:
        return report
    actual = listing[item]
    if not role:
        require(actual.get("path", "").endswith("/" + item + "/SKILL.md"), "skill source not matched")
        return report
    rules = actual["permissions"]
    deny_at = next((i for i, r in enumerate(rules) if r == {"action": "*", "resource": "*", "effect": "deny"}), None)
    _, separator, body = content[4:].partition("\n---\n")
    require(bool(separator) and actual.get("system", "").strip() == body.strip(), "native role text mismatch")
    require(actual["mode"] == ROLES[item] and deny_at is not None and
            all(r["effect"] == "deny" for r in rules[deny_at:]), "effective rules not restricted")
    model = actual.get("model")
    refs = model_refs(call("GET", "/api/model" + QUERY)["data"], providers) if model is not None or packet else []
    if model is not None:
        require(model_identity(model) in refs, "configured model unavailable")
    report.update(configured=True, role=item, mode=actual["mode"], model=model)
    session_args = {"agent": item, "location": {"directory": "/workspace"}}
    if packet:
        if not route:
            default = call("GET", "/api/model/default" + QUERY)["data"]
            require(default is not None and default["enabled"] is True, "session model unavailable")
            route = model_identity({"providerID": default["providerID"], "id": default["id"]})
        require(route in refs, "session model unavailable")
        # Resolve inheritance through the host, then pin that same ref so a
        # role-level setting or a changing default cannot silently replace it.
        session_args["model"] = parse_ref(route)
    session = call("POST", "/api/session", session_args)["data"]
    require(session["agent"] == item, "session selected a different role")
    sid = session["id"]
    prefix = "/api/session/" + sid
    for action in DENIED_ACTIONS:
        result = call("POST", prefix + "/permission", {"agent": item, "action": action, "resources": ["u7-lab-control"]})
        require(result["data"]["effect"] == "deny", "host did not deny " + action)
    report["denied"] = True
    if packet:
        stored = call("GET", prefix)["data"]
        require(stored["agent"] == item, "session selected a different role")
        effective = stored.get("model")
        # OpenCode 2.4.3 records an implicit variant as "default" even
        # when creation omitted it. Never normalize an explicit variant.
        normalized = effective
        if isinstance(effective, dict) and "variant" not in session_args["model"] and effective.get("variant") == "default":
            normalized = {key: value for key, value in effective.items() if key != "variant"}
        require(session.get("model") == effective and normalized == session_args["model"], "session selected a different model")
        report["sessionModel"] = effective
        spec = call("GET", "/openapi.json")
        properties = spec["paths"]["/api/session/{sessionID}/prompt"]["post"]["requestBody"]["content"]["application/json"]["schema"]["properties"]
        require("without starting the agent" in properties["resume"]["description"], "no verified non-running inbox")
        msg = call("POST", prefix + "/prompt", {"text": packet, "delivery": "queue", "resume": False})["data"]
        inbox = call("GET", prefix + "/inbox")["data"]
        require(any(entry["id"] == msg["id"] and entry["sessionID"] == sid and entry["type"] == "user" and
                    entry["payload"]["text"] == packet for entry in inbox), "inbox readback mismatch")
        require(not call("GET", prefix + "/message")["data"], "unexpected conversation activity")
        report["queued"] = True
    return report


def wait_for_host(proc, read):
    end = time.monotonic() + 15
    while time.monotonic() < end and proc.poll() is None:
        try:
            return read()
        except (ConnectionError, TimeoutError, HostNotReady):
            time.sleep(.15)
    raise ValueError("host discovery did not become ready")


def run(req):
    require(os.getcwd() == "/workspace" and os.environ.get("HOME") == "/fixture-home", "isolated workspace required")
    require(not any(Path("/workspace").iterdir()), "expected an empty projected workspace")
    require(all(row.split(":")[0].strip() == "lo" for row in Path("/proc/net/dev").read_text().splitlines()[2:]), "external interface present")
    projection = projection_request(req)
    version = subprocess.check_output(["/opencode", "--version"], timeout=4, text=True).strip()
    require(version == "opencode v2.4.3", "host version not verified")
    item, content, _ = projection
    if content:
        dest = Path(".opencode/agents") / (item + ".md") if item in ROLES else Path(".opencode/skills") / item / "SKILL.md"
        dest.parent.mkdir(parents=True)
        dest.write_text(content)
    # Positive disk controls distinguish completed discovery from a cold, empty response.
    control = "u7-discovery-control"
    for path in (Path(".opencode/skills") / control / "SKILL.md", Path(".opencode/agents") / (control + ".md")):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(f'---\nname: {control}\ndescription: "Independent disk control"\n---\nControl only.')
    with model_fixture() as (config, catalog_url):
        Path(".opencode/opencode.json").write_text(json.dumps(config))
        with native_host(catalog_url) as (proc, call):
            # The ELF advertises built-in providers even with no egress. Only
            # the synthetic providers configured for this lab can be offered.
            return verify(projection, req.get("route"), version, proc, call, control, config["providers"])


if __name__ == "__main__":
    try:
        raw = sys.stdin.buffer.read(256 * 1024 + 1)
        require(len(raw) <= 256 * 1024, "request too large")
        print(json.dumps(run(json.loads(raw))))
    except (ValueError, KeyError, OSError, HostNotReady, subprocess.SubprocessError) as err:
        sys.exit("Offline host verification failed: " + str(err))
