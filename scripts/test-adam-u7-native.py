"""Run effective native inventory and the synthetic routing replay in private namespaces."""

from pathlib import Path
import runpy
import subprocess
import sys


HERE = Path(__file__).resolve().parent


def isolated(mode):
    exchange = runpy.run_path("/exchange.py")
    exchange["ensure_isolated"]()
    oc = Path(".opencode")
    agents = oc / "agents"
    agents.mkdir(parents=True)
    agent = runpy.run_path("/host-test.py")["agent"]

    def control(skill):
        if skill:
            skill_file = oc / "skills/operator-control/SKILL.md"
            skill_file.parent.mkdir(parents=True)
            return skill_file, '---\nname: operator-control\ndescription: "Independent control"\n---\nSeparate skill.\n'
        return agents / "operator-control.md", agent("all")

    controls = dict(control(skill) for skill in (False, True))
    for path, text in controls.items():
        path.write_text(text)
    if mode == "routing":
        (agents / "adam-reviewer.md").write_text(agent("subagent"))
        exchange["main"]()
    elif mode == "absent":
        exchange["inventory"](False)
    else:
        (agents / "adam-orchestrator.md").write_text(agent("primary"))
        for id in exchange["SKILLS"]:
            path = oc / "skills" / id / "SKILL.md"
            path.parent.mkdir(parents=True)
            path.write_text(f'---\nname: {id}\ndescription: "Synthetic skill definition"\n---\nFixture only.\n')
        if mode == "present":
            exchange["inventory"](True)
        else:
            kind = {"unexpected-primary": "primary", "unexpected-subagent": "subagent"}[mode]
            (agents / "adam-analyst.md").write_text(agent(kind))
            try:
                exchange["inventory"](True)
            except ValueError as error:
                assert str(error) == "internal role present in shared project inventory", error
                print(f"Read-only inventory rejected an unexpected internal {kind}.")
            else:
                raise AssertionError("inventory accepted an internal Adam role")
    assert all(path.read_text() == text for path, text in controls.items()), "unrelated definition changed"


def main(binary):
    for mode in ("absent", "present", "unexpected-primary", "unexpected-subagent", "routing"):
        cmd = ["/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
               "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
               "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
               "--dir", "/home/replay", "--dir", "/workspace", "--ro-bind", str(binary), "/opencode",
               "--ro-bind", str(HERE / "opencode_v2_loopback.py"), "/fixture.py",
               "--ro-bind", str(HERE / "test-opencode-v2-host.py"), "/client.py",
                "--ro-bind", str(HERE / "test-adam-u7-host.py"), "/host-test.py",
                "--ro-bind", str(HERE / "adam-u7-host-probe.py"), "/host-probe.py",
               "--ro-bind", str(HERE / "test-adam-u7-exchange.py"), "/exchange.py",
               "--ro-bind", str(Path(__file__).resolve()), "/native-test.py", "--chdir", "/workspace",
               "--setenv", "HOME", "/home/replay", "--setenv", "PATH", "/usr/bin:/bin",
               "--", "/usr/bin/python3", "-IB", "/native-test.py", "--inside", mode]
        subprocess.run(cmd, check=True, timeout=65, env={"PATH": "/usr/bin:/bin"})


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--inside":
        isolated(sys.argv[2])
    elif len(sys.argv) == 2:
        main(Path(sys.argv[1]).resolve(strict=True))
    else:
        sys.exit("Usage: test-adam-u7-native.py OPEN_CODE_ELF")
