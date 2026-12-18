#!/usr/bin/env python3
"""
Generate Figure 1: Verified layered dependency graph of croc core packages
from `report/artifacts/depgraph.json` (produced by `go list -json ./...`).

Every edge drawn is programmatically verified against the parsed Go import graph.
Outputs both vector PDF (for LaTeX/Overleaf) and 300-DPI PNG (for visual inspection).
"""

import json
import os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, FancyArrowPatch


def main():
    with open("report/artifacts/depgraph.json", "r", encoding="utf-8") as f:
        data = json.load(f)
    pkgs = data["packages"]

    # Map display key -> (depgraph key, x, y, level)
    nodes = {
        # L0 (leaf modules)
        "codephrase": ("src/codephrase", 1.3, 0.0, "L0"),
        "receivefs":  ("src/receivefs",  3.3, 0.0, "L0"),
        "logger":     ("src/logger",     5.3, 0.0, "L0"),
        "crypt":      ("src/crypt",      7.3, 0.0, "L0"),
        "bundle":     ("src/bundle",     9.3, 0.0, "L0"),
        "pakekey":    ("src/pakekey",   11.3, 0.0, "L0"),
        # L1
        "utils":      ("src/utils",      2.7, 1.2, "L1"),
        "compress":   ("src/compress",   5.3, 1.2, "L1"),
        # L2
        "models":     ("src/models",     2.7, 2.4, "L2"),
        # L3
        "comm":       ("src/comm",       3.9, 3.6, "L3"),
        # L4
        "message":    ("src/message",    6.7, 4.8, "L4"),
        # L5
        "tcp":        ("src/tcp",        6.7, 6.0, "L5"),
        # L6
        "croc":       ("src/croc",       6.7, 7.2, "L6"),
        # L7
        "cli":        ("src/cli",        5.3, 8.4, "L7"),
        # L8
        "main":       ("root",           5.3, 9.6, "L8"),
    }

    for label, (pkg_key, _, _, expected_lvl) in nodes.items():
        actual_lvl = f"L{pkgs[pkg_key]['level']}"
        assert actual_lvl == expected_lvl, f"Level mismatch for {pkg_key}: {actual_lvl} != {expected_lvl}"

    box_w, box_h = 1.66, 0.62

    def anchor(name, side):
        _, x, y, _ = nodes[name]
        hw, hh = box_w / 2, box_h / 2
        if side == "top":
            return (x, y + hh)
        if side == "bottom":
            return (x, y - hh)
        if side == "left":
            return (x - hw, y)
        if side == "right":
            return (x + hw, y)
        if side == "top-left":
            return (x - hw * 0.55, y + hh)
        if side == "top-right":
            return (x + hw * 0.55, y + hh)
        if side == "bottom-left":
            return (x - hw * 0.55, y - hh)
        if side == "bottom-right":
            return (x + hw * 0.55, y - hh)
        raise ValueError(side)

    # (src, src_side, dst, dst_side, rad, style)
    # Every single edge is verified against depgraph.json and routed cleanly around boxes.
    edges = [
        # L1 -> L0
        ("utils",    "bottom-left",  "codephrase", "top",       0.08, "primary"),
        ("utils",    "bottom-right", "receivefs",  "top",      -0.08, "primary"),
        ("compress", "bottom",       "logger",     "top",       0.00, "primary"),
        # L2 -> L1
        ("models",   "bottom",       "utils",      "top",       0.00, "primary"),
        # L3 -> L2, L1
        ("comm",     "bottom-left",  "models",     "top",       0.08, "primary"),
        ("comm",     "bottom",       "utils",      "right",    -0.18, "direct"),
        # L4 -> L3, L1, L0
        ("message",  "left",         "comm",       "top-right", 0.14, "primary"),
        ("message",  "bottom-left",  "compress",   "top",       0.08, "primary"),
        ("message",  "bottom",       "crypt",      "top",       0.04, "primary"),
        ("message",  "bottom-right", "bundle",     "top",      -0.10, "primary"),
        # L5 -> L4, L3, L0
        ("tcp",      "bottom",       "message",    "top",       0.00, "primary"),
        ("tcp",      "left",         "comm",       "top",       0.16, "direct"),
        ("tcp",      "right",        "crypt",      "top-right",-0.26, "direct"),
        # L6 -> L5, L0
        ("croc",     "bottom",       "tcp",        "top",       0.00, "primary"),
        ("croc",     "right",        "pakekey",    "top",      -0.18, "primary"),
        ("croc",     "left",         "codephrase", "top-left",  0.34, "direct"),
        ("croc",     "left",         "receivefs",  "top-right", 0.14, "direct"),
        # L7 -> L6, L0
        ("cli",      "bottom-right", "croc",       "top-left",  0.08, "primary"),
        ("cli",      "right",        "pakekey",    "top-right",-0.26, "direct"),
        # L8 -> L7, L1
        ("main",     "bottom",       "cli",        "top",       0.00, "primary"),
        ("main",     "left",         "utils",      "left",      0.34, "direct"),
    ]

    for src, _, dst, _, _, _ in edges:
        src_pkg = nodes[src][0]
        dst_pkg = nodes[dst][0]
        assert dst_pkg in pkgs[src_pkg]["imports"], (
            f"INVALID EDGE: {src_pkg} does not directly import {dst_pkg}!"
        )

    tier_colors = {
        "L0": ("#e8f5e9", "#2e7d32"),
        "L1": ("#e3f2fd", "#1565c0"),
        "L2": ("#e3f2fd", "#1565c0"),
        "L3": ("#e3f2fd", "#1565c0"),
        "L4": ("#fff3e0", "#e65100"),
        "L5": ("#f3e5f5", "#6a1b9a"),
        "L6": ("#ffebee", "#c62828"),
        "L7": ("#eceff1", "#37474f"),
        "L8": ("#eceff1", "#263238"),
    }

    fig, ax = plt.subplots(figsize=(11.4, 7.6), dpi=300)
    ax.set_xlim(-1.05, 12.65)
    ax.set_ylim(-0.75, 11.05)
    ax.axis("off")

    # Layer bands + labels
    band_labels = [
        (0.0, "L0"), (1.2, "L1"), (2.4, "L2"), (3.6, "L3"),
        (4.8, "L4"), (6.0, "L5"), (7.2, "L6"), (8.4, "L7"), (9.6, "L8"),
    ]
    for i, (y, lbl) in enumerate(band_labels):
        bg = "#f8fafc" if i % 2 == 0 else "#ffffff"
        ax.axhspan(y - 0.52, y + 0.52, xmin=0.06, xmax=0.99, color=bg, zorder=0)
        ax.text(
            -0.05, y, lbl,
            ha="center", va="center", fontsize=8.5, fontweight="bold",
            color="#475569", family="sans-serif",
            bbox=dict(boxstyle="round,pad=0.22", facecolor="#eef2f6", edgecolor="#cbd5e1", lw=0.8),
            zorder=2,
        )

    # Bottom-Up direction arrow on far left
    ax.annotate(
        "", xy=(-0.62, 9.75), xytext=(-0.62, -0.15),
        arrowprops=dict(arrowstyle="-|>", color="#1565c0", lw=2.0, mutation_scale=14),
        zorder=3,
    )
    ax.text(
        -0.84, 4.8, "Trình tự tích hợp Bottom-Up (L0 → L8)",
        rotation=90, ha="center", va="center", fontsize=9.5,
        fontweight="bold", color="#1565c0",
    )

    # Draw edges
    for src, s_side, dst, d_side, rad, style in edges:
        start = anchor(src, s_side)
        end = anchor(dst, d_side)
        if style == "primary":
            color, lw, ls, alpha = "#334155", 1.4, "-", 0.92
        else:
            color, lw, ls, alpha = "#64748b", 1.0, "--", 0.72

        arrow = FancyArrowPatch(
            start, end,
            connectionstyle=f"arc3,rad={rad}",
            arrowstyle="-|>,head_length=5.5,head_width=3.2",
            color=color, linewidth=lw, linestyle=ls, alpha=alpha,
            shrinkA=2, shrinkB=2, zorder=2,
        )
        ax.add_patch(arrow)

    # Draw nodes on top
    for label, (pkg_key, x, y, lvl) in nodes.items():
        fc, ec = tier_colors[lvl]
        fi = pkgs[pkg_key]["fan_in"]
        fo = pkgs[pkg_key]["fan_out"]
        rect = FancyBboxPatch(
            (x - box_w / 2, y - box_h / 2), box_w, box_h,
            boxstyle="round,pad=0.04,rounding_size=0.12",
            facecolor=fc, edgecolor=ec, linewidth=1.4, zorder=4,
        )
        ax.add_patch(rect)
        ax.text(
            x, y + 0.08, label,
            ha="center", va="center", fontsize=9.2, fontweight="bold",
            color="#0f172a", family="monospace", zorder=5,
        )
        ax.text(
            x, y - 0.17, f"in:{fi} / out:{fo}",
            ha="center", va="center", fontsize=7.0,
            color="#475569", family="sans-serif", zorder=5,
        )

    # Legend cleanly placed below title at top-right (zero overlap with title or arrows)
    legend_items = [
        ("#e8f5e9", "#2e7d32", "L0: Module lá (Unit Test)"),
        ("#e3f2fd", "#1565c0", "L1–L3: Nén, tiện ích & khung truyền"),
        ("#fff3e0", "#e65100", "L4: Đóng gói bản tin (Integration)"),
        ("#f3e5f5", "#6a1b9a", "L5: Máy chủ TCP Relay (Integration)"),
        ("#ffebee", "#c62828", "L6: Lõi truyền tệp croc (Integration)"),
        ("#eceff1", "#37474f", "L7–L8: CLI & thực thi (System E2E)"),
    ]
    lx, ly = 8.45, 9.75
    ax.add_patch(FancyBboxPatch(
        (lx - 0.2, ly - 2.38), 4.15, 2.75,
        boxstyle="round,pad=0.08,rounding_size=0.14",
        facecolor="#ffffff", edgecolor="#cbd5e1", linewidth=1.0, zorder=4,
    ))
    ax.text(lx, ly + 0.14, "Chú giải tầng phụ thuộc", fontsize=8.5, fontweight="bold", color="#1e293b", zorder=5)
    for idx, (fc, ec, desc) in enumerate(legend_items):
        row_y = ly - 0.20 - idx * 0.31
        ax.add_patch(FancyBboxPatch(
            (lx, row_y - 0.09), 0.30, 0.18,
            boxstyle="round,pad=0.01,rounding_size=0.04",
            facecolor=fc, edgecolor=ec, linewidth=1.0, zorder=5,
        ))
        ax.text(lx + 0.42, row_y, desc, fontsize=7.4, va="center", color="#334155", zorder=5)

    ax.text(
        lx, ly - 2.15,
        "Mũi tên A → B: A import trực tiếp B\n(nét đứt: cạnh vượt tầng; giản lược cạnh → logger)",
        fontsize=6.8, color="#64748b", va="center", zorder=5,
    )

    # Title centered cleanly above all bands and legend
    ax.text(
        5.8, 10.65,
        "Đồ thị phụ thuộc các package cốt lõi của croc (trích xuất từ go list)",
        ha="center", va="center", fontsize=11.5, fontweight="bold", color="#0f172a",
    )

    os.makedirs("report/figures", exist_ok=True)
    pdf_path = "report/figures/depgraph.pdf"
    png_path = "report/figures/depgraph.png"
    fig.savefig(pdf_path, bbox_inches="tight", pad_inches=0.08)
    fig.savefig(png_path, bbox_inches="tight", pad_inches=0.08, dpi=300)
    plt.close(fig)
    print(f"Verified {len(edges)} edges against depgraph.json.")
    print(f"Saved: {pdf_path} and {png_path}")


if __name__ == "__main__":
    main()
