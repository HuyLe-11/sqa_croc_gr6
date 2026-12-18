#!/usr/bin/env python3
"""
SQA Module Dependency Graph Parser for croc (Go).

Uses `go list -json ./...` to extract internal package dependencies, compute
fan-in / fan-out metrics, assign bottom-up topological integration levels,
and export a Graphviz DOT file + summary report for integration testing.
"""

import argparse
import json
import subprocess
import sys
from collections import defaultdict, deque


def load_packages():
    out = subprocess.check_output(["go", "list", "-json", "./..."], text=True)
    dec = json.JSONDecoder()
    pos = 0
    raw_pkgs = []
    while pos < len(out):
        while pos < len(out) and out[pos].isspace():
            pos += 1
        if pos >= len(out):
            break
        obj, pos = dec.raw_decode(out, pos)
        raw_pkgs.append(obj)

    module_path = None
    for p in raw_pkgs:
        mod = p.get("Module")
        if mod and mod.get("Main"):
            module_path = mod["Path"]
            break
    if not module_path:
        module_path = "github.com/schollz/croc/v11"

    prefix = module_path + "/"
    pkgs = {}
    for p in raw_pkgs:
        ip = p["ImportPath"]
        short = ip[len(prefix):] if ip.startswith(prefix) else ("root" if ip == module_path else ip)
        internal_imports = sorted(
            imp[len(prefix):]
            for imp in p.get("Imports", [])
            if imp.startswith(prefix)
        )
        pkgs[short] = {
            "import_path": ip,
            "go_files": p.get("GoFiles", []),
            "test_files": p.get("TestGoFiles", []) + p.get("XTestGoFiles", []),
            "imports": internal_imports,
        }
    return module_path, pkgs


def compute_levels(pkgs):
    """Assign bottom-up integration levels (Level 0 = leaf modules with 0 internal deps)."""
    in_degree = {name: len(info["imports"]) for name, info in pkgs.items()}
    dependents = defaultdict(list)
    for name, info in pkgs.items():
        for dep in info["imports"]:
            if dep in pkgs:
                dependents[dep].append(name)

    levels = {}
    queue = deque(sorted(n for n, d in in_degree.items() if d == 0))
    for n in queue:
        levels[n] = 0

    while queue:
        u = queue.popleft()
        for v in sorted(dependents[u]):
            in_degree[v] -= 1
            if in_degree[v] == 0:
                levels[v] = max(levels[dep] for dep in pkgs[v]["imports"] if dep in levels) + 1
                queue.append(v)

    fan_in = {name: len(dependents[name]) for name in pkgs}
    fan_out = {name: len(info["imports"]) for name, info in pkgs.items()}
    return levels, fan_in, fan_out, dependents


def filter_subgraph(pkgs, roots):
    """Return transitive closure of packages reachable from roots."""
    keep = set()
    stack = list(roots)
    while stack:
        cur = stack.pop()
        if cur in keep or cur not in pkgs:
            continue
        keep.add(cur)
        for dep in pkgs[cur]["imports"]:
            stack.append(dep)
    return {k: v for k, v in pkgs.items() if k in keep}


def export_dot(pkgs, levels, out_path):
    level_colors = {
        0: "#e8f5e9",
        1: "#e3f2fd",
        2: "#fff3e0",
        3: "#f3e5f5",
        4: "#ffebee",
        5: "#fce4ec",
    }
    lines = [
        "digraph croc_dependencies {",
        "  rankdir=BT;",
        '  node [shape=box, style="rounded,filled", fontname="Helvetica", fontsize=10];',
        '  edge [color="#555555", arrowsize=0.7];',
    ]
    by_level = defaultdict(list)
    for name in sorted(pkgs):
        lvl = levels.get(name, -1)
        by_level[lvl].append(name)

    for lvl in sorted(by_level):
        color = level_colors.get(lvl, "#eeeeee")
        lines.append(f"  // Level {lvl}")
        lines.append("  { rank=same;")
        for name in by_level[lvl]:
            label = f"{name}\\n(L{lvl})"
            lines.append(f'    "{name}" [label="{label}", fillcolor="{color}"];')
        lines.append("  }")

    for name in sorted(pkgs):
        for dep in pkgs[name]["imports"]:
            if dep in pkgs:
                lines.append(f'  "{name}" -> "{dep}";')

    lines.append("}")
    with open(out_path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")


def main():
    parser = argparse.ArgumentParser(description="Parse croc Go module dependencies.")
    parser.add_argument("--dot", help="Write Graphviz DOT graph to file")
    parser.add_argument("--roots", nargs="*", help="Filter subgraph reachable from given root packages")
    parser.add_argument("--json-out", help="Write parsed dependency analysis to JSON file")
    args = parser.parse_args()

    module_path, pkgs = load_packages()
    if args.roots:
        pkgs = filter_subgraph(pkgs, args.roots)

    levels, fan_in, fan_out, _ = compute_levels(pkgs)

    print(f"Module: {module_path}")
    print(f"Total packages analyzed: {len(pkgs)}")
    print("=" * 86)
    print(f"{'Level':<6} {'Package':<26} {'Files':<6} {'Tests':<6} {'FanIn':<6} {'FanOut':<7} {'Internal Dependencies'}")
    print("-" * 86)

    for name in sorted(pkgs, key=lambda n: (levels.get(n, 99), -fan_in[n], n)):
        info = pkgs[name]
        deps = ", ".join(info["imports"]) if info["imports"] else "(none - leaf)"
        print(
            f"L{levels.get(name, -1):<5} {name:<26} {len(info['go_files']):<6} "
            f"{len(info['test_files']):<6} {fan_in[name]:<6} {fan_out[name]:<7} {deps}"
        )

    by_level = defaultdict(list)
    for name, lvl in levels.items():
        by_level[lvl].append(name)

    print("\nBottom-Up Integration Order:")
    for lvl in sorted(by_level):
        print(f"  Level {lvl}: {', '.join(sorted(by_level[lvl]))}")

    if args.dot:
        export_dot(pkgs, levels, args.dot)
        print(f"\nDOT graph exported to: {args.dot}")

    if args.json_out:
        summary = {
            "module": module_path,
            "packages": {
                n: {
                    "level": levels.get(n, -1),
                    "fan_in": fan_in[n],
                    "fan_out": fan_out[n],
                    "go_files": len(pkgs[n]["go_files"]),
                    "test_files": len(pkgs[n]["test_files"]),
                    "imports": pkgs[n]["imports"],
                }
                for n in sorted(pkgs)
            },
        }
        with open(args.json_out, "w", encoding="utf-8") as f:
            json.dump(summary, f, indent=2)
        print(f"JSON summary exported to: {args.json_out}")


if __name__ == "__main__":
    main()
