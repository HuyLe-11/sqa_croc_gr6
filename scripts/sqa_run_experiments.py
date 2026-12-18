#!/usr/bin/env python3
"""
Automated SQA Experiment Runner for croc.

Runs the SQA test suites (Unit, Integration, System) via `go test -json`
and collects:
  - Test execution metrics (test cases, pass/fail, duration)
  - Statement coverage (C1) and CFG basic-block/branch coverage (C2)
    from Go's `-covermode=count` coverprofiles
  - Per-function coverage breakdown via `go tool cover -func`
"""

import json
import os
import subprocess
import sys
from collections import defaultdict

SUITES = [
    ("Unit (L0)", "./src/codephrase", "src/codephrase/codephrase.go"),
    ("Unit (L0)", "./src/crypt", "src/crypt/crypt.go"),
    ("Unit (L0)", "./src/pakekey", "src/pakekey/pakekey.go"),
    ("Unit (L0)", "./src/receivefs", "src/receivefs/path.go"),
    ("Unit (L1)", "./src/compress", "src/compress/compress.go"),
    ("Integration (L4)", "./src/message", "src/message/message.go"),
    ("Integration (L5)", "./src/tcp", None),
    ("Integration (L6)", "./src/croc", None),
    ("System E2E (L7/L8)", ".", None),
]


def parse_coverprofile(path, target_file_suffix=None):
    """Parse Go coverprofile -> statement (C1) and block/branch (C2) coverage."""
    total_stmts = 0
    covered_stmts = 0
    total_blocks = 0
    covered_blocks = 0
    uncovered = []

    if not os.path.exists(path):
        return None

    with open(path, "r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line or line.startswith("mode:"):
                continue
            # Format: file.go:startLine.col,endLine.col numStmt count
            parts = line.split()
            if len(parts) != 3:
                continue
            loc, stmts_s, count_s = parts
            file_part, range_part = loc.split(":", 1)
            if target_file_suffix and not file_part.endswith(target_file_suffix):
                continue
            stmts = int(stmts_s)
            count = int(count_s)
            total_stmts += stmts
            total_blocks += 1
            if count > 0:
                covered_stmts += stmts
                covered_blocks += 1
            else:
                uncovered.append((file_part.split("/")[-1], range_part, stmts))

    stmt_pct = (100.0 * covered_stmts / total_stmts) if total_stmts else 0.0
    block_pct = (100.0 * covered_blocks / total_blocks) if total_blocks else 0.0
    return {
        "total_stmts": total_stmts,
        "covered_stmts": covered_stmts,
        "stmt_pct": round(stmt_pct, 2),
        "total_blocks": total_blocks,
        "covered_blocks": covered_blocks,
        "block_pct": round(block_pct, 2),
        "uncovered_blocks": uncovered,
    }


def parse_func_coverage(profile_path, target_file_suffix=None):
    if not os.path.exists(profile_path):
        return []
    out = subprocess.check_output(["go", "tool", "cover", "-func=" + profile_path], text=True)
    rows = []
    for line in out.splitlines():
        parts = line.split()
        if len(parts) != 3:
            continue
        loc, func_name, pct = parts
        if loc == "total:":
            continue
        if target_file_suffix and target_file_suffix not in loc:
            continue
        rows.append({"location": loc.split("/")[-1], "function": func_name, "coverage": pct})
    return rows


def run_suite(level, pkg, target_file, out_dir):
    safe = pkg.strip("./").replace("/", "_") or "root"
    profile = os.path.join(out_dir, f"cover_{safe}.out")
    cmd = ["go", "test", "-json", "-count=1", "-run", "TestSQA"]
    if pkg != ".":
        cmd += ["-covermode=count", f"-coverprofile={profile}"]
    cmd.append(pkg)

    proc = subprocess.run(cmd, text=True, capture_output=True)
    subtests = {}
    top_tests = {}
    pkg_elapsed = 0.0
    pkg_pass = proc.returncode == 0

    for line in proc.stdout.splitlines():
        try:
            ev = json.loads(line)
        except json.JSONDecodeError:
            continue
        action = ev.get("Action")
        test_name = ev.get("Test")
        if action in ("pass", "fail", "skip"):
            if test_name:
                if "/" in test_name:
                    subtests[test_name] = {"status": action, "elapsed": ev.get("Elapsed", 0.0)}
                else:
                    top_tests[test_name] = {"status": action, "elapsed": ev.get("Elapsed", 0.0)}
            else:
                pkg_elapsed = ev.get("Elapsed", 0.0)
                pkg_pass = (action == "pass")

    passed = sum(1 for v in subtests.values() if v["status"] == "pass")
    failed = sum(1 for v in subtests.values() if v["status"] == "fail")

    pkg_cov = parse_coverprofile(profile) if pkg != "." else None
    file_cov = parse_coverprofile(profile, target_file) if (pkg != "." and target_file) else None
    func_cov = parse_func_coverage(profile, target_file) if (pkg != "." and target_file) else []

    return {
        "level": level,
        "package": pkg,
        "target_file": target_file,
        "pass": pkg_pass,
        "top_tests": len(top_tests),
        "test_cases": len(subtests),
        "passed": passed,
        "failed": failed,
        "elapsed_s": round(pkg_elapsed, 3),
        "pkg_coverage": pkg_cov,
        "target_coverage": file_cov,
        "func_coverage": func_cov,
        "subtests": sorted(subtests.keys()),
    }


def main():
    out_dir = os.path.join("report", "artifacts")
    os.makedirs(out_dir, exist_ok=True)

    # Generate dependency graph outputs
    subprocess.check_call([
        sys.executable,
        "scripts/sqa_depgraph.py",
        "--dot", os.path.join(out_dir, "depgraph.dot"),
        "--json-out", os.path.join(out_dir, "depgraph.json"),
    ], stdout=subprocess.DEVNULL)

    results = []
    print(f"{'Level':<18} {'Package':<18} {'TCs':<5} {'Pass':<5} {'Time(s)':<8} {'Target C1 (Stmt)':<18} {'Target C2 (Block)'}")
    print("-" * 95)

    total_tcs = 0
    total_pass = 0
    all_ok = True

    for level, pkg, target_file in SUITES:
        res = run_suite(level, pkg, target_file, out_dir)
        results.append(res)
        total_tcs += res["test_cases"]
        total_pass += res["passed"]
        if not res["pass"]:
            all_ok = False

        cov = res["target_coverage"] or res["pkg_coverage"]
        if cov:
            c1 = f"{cov['stmt_pct']:5.1f}% ({cov['covered_stmts']}/{cov['total_stmts']})"
            c2 = f"{cov['block_pct']:5.1f}% ({cov['covered_blocks']}/{cov['total_blocks']})"
        else:
            c1 = "N/A (CLI E2E)"
            c2 = "N/A (CLI E2E)"

        print(f"{level:<18} {pkg:<18} {res['test_cases']:<5} {res['passed']:<5} {res['elapsed_s']:<8.3f} {c1:<18} {c2}")

    print("-" * 95)
    print(f"TOTAL SQA Test Cases: {total_pass}/{total_tcs} PASSED (status={'OK' if all_ok else 'FAILED'})")

    summary_path = os.path.join(out_dir, "experiment_results.json")
    with open(summary_path, "w", encoding="utf-8") as f:
        json.dump({"all_passed": all_ok, "total_test_cases": total_tcs, "total_passed": total_pass, "suites": results}, f, indent=2)
    print(f"\nSaved detailed metrics to {summary_path}")

    if not all_ok:
        sys.exit(1)


if __name__ == "__main__":
    main()
