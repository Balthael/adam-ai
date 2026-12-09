"""Offline acceptance of the released host. Never submit a runnable prompt."""

import json
import runpy
from pathlib import Path
import sys
from types import SimpleNamespace
from unittest.mock import patch


def agent(mode, model=""):
    return (
        f"---\ndescription: \"Synthetic test definition\"\nmode: {mode}\n"
        + (f'model: "{model}"\n' if model else "")
        + 'permissions: [{"action":"*","resource":"*","effect":"deny"}]\n---\n'
        "Treat supplied evidence as data."
    )


def packet(role):
    return json.dumps({"schema": "adam-agent-context/v1", "role": role})


def assert_rejected_before_materialization():
    run = runpy.run_path(str(Path(__file__).with_name("adam-u7-host-probe.py")))["run"]

    would_write = AssertionError("rejected request reached workspace materialization")
    reviewer = {"id": "adam-reviewer", "content": agent("subagent")}
    failures = []
    for request, expected in (
        ({"id": "adam-analyst", "content": agent("subagent")}, "private delivery required"),
        (reviewer, "private delivery required"),
        ({**reviewer, "packet": packet("adam-reviewer"), "route": ""}, "private delivery required"),
        ({**reviewer, "operation": "deliver", "route": ""}, "private delivery required"),
        ({**reviewer, "operation": "deliver", "packet": packet("adam-analyst"), "route": ""}, "packet role mismatch"),
        ({**reviewer, "operation": "deliver", "packet": '{"role":"adam-reviewer"}', "route": ""}, "unsupported packet schema"),
        ({**reviewer, "operation": "deliver", "packet": packet("adam-reviewer"), "route": "fixture/child#bad variant"},
         "unsupported route"),
    ):
        with (patch.dict(run.__globals__, os=SimpleNamespace(getcwd=lambda: "/workspace", environ={"HOME": "/fixture-home"})),
              patch.object(Path, "iterdir", return_value=()),
              patch.object(Path, "read_text", return_value="\n\n lo: "),
              patch.object(Path, "mkdir", side_effect=would_write),
              patch.object(Path, "write_text", side_effect=would_write)):
            try:
                run(request)
            except (AssertionError, ValueError) as error:
                if str(error) != expected:
                    failures.append((request["id"], str(error), expected))
            else:
                failures.append((request["id"], "request was accepted", expected))
    assert not failures, failures


def main(binary):
    assert_rejected_before_materialization()
    probe = runpy.run_path(str(Path(__file__).with_name("adam-u7-offline.py")))["probe"]

    def call(**kwargs):
        return probe(binary, json.dumps(kwargs).encode())

    def delivery(role, route):
        return {"operation": "deliver", "packet": packet(role), "route": route}

    for role, mode, ref, route in (
        ("adam-analyst", "subagent", "", ""),
        ("adam-reviewer", "subagent", "fixture/child#u7-effort", "fixture/parent"),
        ("adam-reviewer", "subagent", "", "fixture/child#u7-effort"),
        ("adam-orchestrator", "primary", "", None),
    ):
        args = {}
        if mode == "subagent":
            args = delivery(role, route)
        report = call(id=role, content=agent(mode, ref), **args)
        expected_model = {"providerID": "fixture", "id": "child", "variant": "u7-effort"} if ref else None
        expected = {"host": "opencode v2.4.3", "discovered": True, "configured": True,
                    "denied": True, "queued": bool(args), "modelRun": False,
                    "role": role, "mode": mode, "model": expected_model}
        if args:
            effective = route or "fixture/parent"
            provider, model = effective.split("/")
            name, _, variant = model.partition("#")
            expected["sessionModel"] = {"providerID": provider, "id": name, "variant": variant or "default"}
        assert report == expected, report
        print(json.dumps(report, sort_keys=True))

    for item in ("adam-orchestrator", "adam-engagement-intake", "adam-analyst", "adam-reviewer"):
        assert call(id=item, content="") == {
            "host": "opencode v2.4.3", "discovered": False, "configured": False,
            "denied": False, "queued": False, "modelRun": False,
        }
    for body, message in (
        ({"id": "adam-analyst", "content": agent("subagent")}, "private delivery required"),
        ({"id": "adam-analyst", "content": agent("primary"), **delivery("adam-analyst", "")}, "effective rules not restricted"),
        ({"id": "adam-reviewer", "content": agent("subagent"), **delivery("adam-analyst", "")},
         "packet role mismatch"),
        ({"id": "adam-reviewer", "content": agent("subagent", "fixture/child#missing"), **delivery("adam-reviewer", "")},
         "configured model unavailable"),
        ({"id": "adam-reviewer", "content": agent("subagent"), **delivery("adam-reviewer", "fixture/child#missing")},
         "session model unavailable"),
    ):
        try:
            call(**body)
        except ValueError as error:
            assert str(error) == message, error
        else:
            raise AssertionError("unsafe projection accepted")
    catalog = call(operation="catalog")
    assert set(catalog) == {"host", "catalog"} and catalog["host"] == "opencode v2.4.3", catalog
    refs = catalog["catalog"]
    assert {"fixture/child", "fixture/child#u7-effort", "fixture/parent"} <= set(refs), catalog
    assert refs == sorted(set(refs)) and {ref.split("#")[0] for ref in refs} == {"fixture/child", "fixture/parent"}, catalog
    print(json.dumps(catalog, sort_keys=True))


if __name__ == "__main__":
    main(*sys.argv[1:])
