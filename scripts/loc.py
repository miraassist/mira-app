#!/usr/bin/env python3
"""Lines and functions of Mira's repositories, split into code, tests, test
infrastructure, skills and docs.

    scripts/loc.py                  this repository and its siblings lares-agent, mira-fritz
    scripts/loc.py ../other ...     these as well (any git repository)

Counts the files git tracks: lines that are not blank, and functions (Go
`func`, Python and Starlark `def`, JavaScript `function` and named arrow
functions). Comments count as lines.
"""

import re
import subprocess
import sys
from pathlib import Path

CODE = {".go", ".py", ".js", ".ts", ".html", ".css", ".sh", ".star", ".sql"}
DOCS = {".md", ".feature"}
CATEGORIES = ["code", "tests", "test infra", "skills", "docs"]

FUNC = {
    ".go": re.compile(r"^func\b"),
    ".py": re.compile(r"^\s*(async\s+)?def\s"),
    ".star": re.compile(r"^\s*def\s"),
    ".js": re.compile(r"\bfunction\b\s*\w*\s*\(|^\s*(const|let)\s+\w+\s*=\s*(async\s*)?\([^)]*\)\s*=>"),
    ".ts": re.compile(r"\bfunction\b\s*\w*\s*\(|^\s*(const|let)\s+\w+\s*=\s*(async\s*)?\([^)]*\)\s*=>"),
}
TEST_FUNC = {
    ".go": re.compile(r"^func (Test|Benchmark|Fuzz)\w*\("),
    ".py": re.compile(r"^\s*(async\s+)?def test_"),
}
INFRA_DIRS = ("testenv/", "evals/", "internal/testsupport/", "testsupport/", "fakes/", "testdata/")


def category(path: str) -> str | None:
    p = Path(path)
    ext = p.suffix
    name = p.name
    if path.startswith("skills/") or "/skills/" in path:
        return "skills" if ext in CODE | DOCS | {".yaml", ".yml"} else None
    if ext in DOCS:
        return "docs"
    if ext not in CODE or name.endswith(".min.js"):
        return None
    if any(path.startswith(d) or f"/{d}" in path for d in INFRA_DIRS) or "_fake" in path or "fake" in p.parts[0:1]:
        return "test infra"
    if name.endswith(("_test.go", "_test.py")) or name.startswith("test_") or ".test." in name or "tests" in p.parts:
        return "tests"
    return "code"


def count(repo: Path) -> dict:
    files = (
        subprocess.run(["git", "-C", str(repo), "ls-files", "-z"], check=True, capture_output=True)
        .stdout.decode()
        .split("\0")
    )
    out = {c: {"files": 0, "lines": 0, "funcs": 0} for c in CATEGORIES}
    out["test funcs"] = 0
    for f in filter(None, files):
        c = category(f)
        if c is None:
            continue
        path = repo / f
        try:
            # A test page in another encoding counts by its lines all the same.
            text = path.read_text(encoding="utf-8", errors="replace")
        except OSError as err:
            print(f"warning: {path} not counted: {err}", file=sys.stderr)
            continue
        ext = Path(f).suffix
        lines = [line for line in text.splitlines() if line.strip()]
        out[c]["files"] += 1
        out[c]["lines"] += len(lines)
        if ext in FUNC:
            out[c]["funcs"] += sum(1 for line in lines if FUNC[ext].search(line))
        if c == "tests" and ext in TEST_FUNC:
            out["test funcs"] += sum(1 for line in lines if TEST_FUNC[ext].search(line))
    return out


def main() -> int:
    here = Path(__file__).resolve().parent.parent
    repos = [here] + [here.parent / n for n in ("lares-agent", "mira-fritz")]
    repos += [Path(a).resolve() for a in sys.argv[1:]]
    seen, results = set(), []
    for r in repos:
        if r in seen:
            continue
        seen.add(r)
        if not (r / ".git").exists():
            print(f"warning: {r} is not a git repository, left out", file=sys.stderr)
            continue
        results.append((r.name, count(r)))

    head = f"{'repository':<16}" + "".join(f"{c:>22}" for c in CATEGORIES) + f"{'test funcs':>12}"
    print("lines (functions) per category; files git tracks, blank lines left out\n")
    print(head)
    print("-" * len(head))
    total = {c: {"lines": 0, "funcs": 0} for c in CATEGORIES}
    total_tests = 0
    for name, res in results:
        row = f"{name:<16}"
        for c in CATEGORIES:
            row += f"{res[c]['lines']:>14,} ({res[c]['funcs']:>5,})"
            total[c]["lines"] += res[c]["lines"]
            total[c]["funcs"] += res[c]["funcs"]
        row += f"{res['test funcs']:>12,}"
        total_tests += res["test funcs"]
        print(row)
    print("-" * len(head))
    row = f"{'total':<16}" + "".join(f"{total[c]['lines']:>14,} ({total[c]['funcs']:>5,})" for c in CATEGORIES)
    print(row + f"{total_tests:>12,}")
    code = total["code"]["lines"]
    tests = total["tests"]["lines"] + total["test infra"]["lines"]
    if code:
        print(f"\ntests and test infra per line of code: {tests / code:.2f}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
