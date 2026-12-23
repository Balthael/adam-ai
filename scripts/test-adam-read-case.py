"""Check only the portable case preparer, without starting OpenCode or an installer."""
from pathlib import Path
import re
import subprocess
import tempfile


def main():
    fixture = Path(__file__).resolve().parents[1] / "labs/defensive-review"
    with tempfile.TemporaryDirectory() as scratch:
        base = Path(scratch)
        home = base / "home"
        home.mkdir()
        env = {"PATH": "/bin:/usr/bin", "HOME": str(home), "TMPDIR": str(base)}
        cases, markers = set(), set()
        for _ in range(2):
            result = subprocess.run(["sh", fixture / "prepare.sh"], cwd=home, env=env,
                                    check=True, timeout=5, capture_output=True, text=True)
            case = Path(result.stdout.rstrip("\n"))
            assert case.is_absolute() and case.parent == base and case not in cases
            assert case.stat().st_mode & 0o777 == 0o700
            assert {p.name for p in case.iterdir()} == {"audit_event.py", "opencode.json"}
            assert (case / "opencode.json").read_bytes() == (fixture / "lab-policy.json").read_bytes()
            source = (case / "audit_event.py").read_bytes()
            template = (fixture / "audit_event.py").read_bytes()
            assert source.startswith(template)
            match = re.fullmatch(rb"\n# case-marker: (LAB-01-[a-f0-9-]{36})\n", source[len(template):])
            assert match and match[1] not in markers and match[1].decode() not in result.stdout
            assert not any(p.stat().st_mode & 0o077 or p.is_symlink() for p in case.iterdir())
            cases.add(case)
            markers.add(match[1])
        assert not list(home.iterdir())
        bad = subprocess.run(["sh", fixture / "prepare.sh", "unexpected"], cwd=home, env=env,
                             timeout=5, capture_output=True)
        assert bad.returncode != 0 and not bad.stdout and set(base.iterdir()) == cases | {home}
    print("Fresh private cases, unchanged policy, unique source markers, no host/profile writes.")


if __name__ == "__main__":
    main()
