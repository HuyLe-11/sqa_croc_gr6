#!/usr/bin/env python3
"""
Generate classic textbook-style Control Flow Graphs (CFG) matching the
UET SQA standard notation (start dot, numbered white circles, bullseye end dot):
  - Two versions for `codephrase.Parse`: with numbered code side-by-side & CFG only.
  - Two versions for `receivefs.Normalize`: with numbered code side-by-side & CFG only.

Outputs vector PDF (for LaTeX/TexPage/Overleaf) and 300-DPI PNG (for visual inspection).
"""

import math
import os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import Circle, FancyArrowPatch


def draw_start(ax, x, y, r=0.14):
    ax.add_patch(Circle((x, y), r, facecolor="black", edgecolor="black", linewidth=1.2, zorder=5))


def draw_end(ax, x, y, r_outer=0.22, r_inner=0.13):
    ax.add_patch(Circle((x, y), r_outer, facecolor="white", edgecolor="black", linewidth=1.3, zorder=5))
    ax.add_patch(Circle((x, y), r_inner, facecolor="black", edgecolor="black", linewidth=1.0, zorder=6))


def draw_node(ax, x, y, label, r=0.31, fontsize=9.2):
    ax.add_patch(Circle((x, y), r, facecolor="white", edgecolor="black", linewidth=1.25, zorder=5))
    ax.text(x, y, label, ha="center", va="center", fontsize=fontsize, color="black",
            family="sans-serif", zorder=6)


def edge_points(p1, r1, p2, r2):
    dx = p2[0] - p1[0]
    dy = p2[1] - p1[1]
    dist = math.hypot(dx, dy)
    if dist == 0:
        return p1, p2
    ux, uy = dx / dist, dy / dist
    return (p1[0] + ux * r1, p1[1] + uy * r1), (p2[0] - ux * r2, p2[1] - uy * r2)


def draw_arrow(ax, p1, p2, r1=0.31, r2=0.31, rad=0.0, lw=1.15):
    if rad == 0.0:
        s, e = edge_points(p1, r1, p2, r2)
        arrow = FancyArrowPatch(
            s, e,
            arrowstyle="-|>,head_length=5.5,head_width=3.2",
            color="black", linewidth=lw, shrinkA=0, shrinkB=0, zorder=4,
        )
    else:
        arrow = FancyArrowPatch(
            p1, p2,
            connectionstyle=f"arc3,rad={rad}",
            arrowstyle="-|>,head_length=5.5,head_width=3.2",
            color="black", linewidth=lw,
            shrinkA=r1 * 22, shrinkB=r2 * 22, zorder=4,
        )
    ax.add_patch(arrow)


def draw_polyline_arrow(ax, pts, lw=1.15):
    """Draw a smooth clean orthogonal/routed path ending in a sharp arrowhead."""
    xs = [p[0] for p in pts[:-1]]
    ys = [p[1] for p in pts[:-1]]
    if len(pts) >= 2:
        # Draw all segments except the last tip
        ax.plot([p[0] for p in pts[:-1]], [p[1] for p in pts[:-1]],
                color="black", linewidth=lw, solid_capstyle="round", solid_joinstyle="round", zorder=4)
        arrow = FancyArrowPatch(
            pts[-2], pts[-1],
            arrowstyle="-|>,head_length=5.5,head_width=3.2",
            color="black", linewidth=lw, shrinkA=0, shrinkB=0, zorder=4,
        )
        ax.add_patch(arrow)


# ============================================================================
# 1. codephrase.Parse(secret string)
# ============================================================================
PARSE_CODE = [
    "func Parse(secret string) (Components, error) {",
    " 1. if len(secret) < 6 {",
    " 2.     return Components{}, ErrCodeTooShort",
    "    }",
    " 3. roomSelector := secret[:4]",
    " 4. passphrase := secret[5:]",
    " 5. format := FormatLegacy",
    " 6. if words, ok := threeEFFWords(secret); ok {",
    " 7.     roomSelector = words[0]",
    " 8.     passphrase = strings.Join(words[1:], \"-\")",
    " 9.     format = FormatThreeWord",
    "10. } else if words, ok := lowercaseWords(secret, 3); ok {",
    "11.     roomSelector = words[0]",
    "12.     passphrase = strings.Join(words[1:], \"-\")",
    "13.     format = FormatThreeWord",
    "14. } else if words, ok := lowercaseWords(secret, 4); ok {",
    "15.     roomSelector = strings.Join(words[:2], \"-\")",
    "16.     passphrase = strings.Join(words[2:], \"-\")",
    "17.     format = FormatFourWord",
    "    }",
    "18. digest := sha256.Sum256([]byte(roomSelector + \"croc\"))",
    "19. return Components{hex.EncodeToString(digest[:]),",
    "        passphrase, format}, nil",
    "}",
]


def render_parse_cfg(ax, x_off=0.0):
    R = 0.34
    R_START = 0.14
    R_END = 0.22

    # Node coordinates
    pos = {
        "S":     (x_off + 0.0,  8.6),
        "1":     (x_off + 0.0,  7.7),
        "2":     (x_off + 1.45, 6.8),
        "3-5":   (x_off + 0.0,  6.5),
        "6":     (x_off + 0.0,  5.4),
        "7-9":   (x_off - 1.35, 4.5),
        "10":    (x_off + 0.0,  4.2),
        "11-13": (x_off - 1.35, 3.3),
        "14":    (x_off + 0.0,  3.0),
        "15-17": (x_off - 1.35, 2.1),
        "18,19": (x_off + 0.0,  1.2),
        "E":     (x_off + 0.0,  0.15),
    }

    # Draw start & end
    draw_start(ax, *pos["S"], r=R_START)
    draw_end(ax, *pos["E"], r_outer=R_END, r_inner=0.13)

    # Draw numbered circles
    for key in ["1", "2", "3-5", "6", "7-9", "10", "11-13", "14", "15-17", "18,19"]:
        fs = 7.2 if len(key) >= 5 else (8.2 if len(key) >= 3 else 9.2)
        draw_node(ax, *pos[key], key, r=R, fontsize=fs)

    # Straight spine edges
    draw_arrow(ax, pos["S"], pos["1"], r1=R_START, r2=R)
    draw_arrow(ax, pos["1"], pos["3-5"], r1=R, r2=R)
    draw_arrow(ax, pos["3-5"], pos["6"], r1=R, r2=R)
    draw_arrow(ax, pos["6"], pos["10"], r1=R, r2=R)
    draw_arrow(ax, pos["10"], pos["14"], r1=R, r2=R)
    draw_arrow(ax, pos["14"], pos["18,19"], r1=R, r2=R)
    draw_arrow(ax, pos["18,19"], pos["E"], r1=R, r2=R_END)

    # Branch 1 -> 2 -> End (curved right, exactly like Hình 6.3!)
    p1_out = (pos["1"][0] + R, pos["1"][1])
    p2_in  = (pos["2"][0], pos["2"][1] + R)
    ax.add_patch(FancyArrowPatch(
        p1_out, p2_in, connectionstyle="arc3,rad=-0.28",
        arrowstyle="-|>,head_length=5.5,head_width=3.2", color="black", linewidth=1.15, zorder=4
    ))
    p2_out = (pos["2"][0], pos["2"][1] - R)
    pe_in  = (pos["E"][0] + R_END, pos["E"][1])
    ax.add_patch(FancyArrowPatch(
        p2_out, pe_in, connectionstyle="arc3,rad=-0.22",
        arrowstyle="-|>,head_length=5.5,head_width=3.2", color="black", linewidth=1.15, zorder=4
    ))

    # Left true branches: 6 -> 7-9, 10 -> 11-13, 14 -> 15-17
    for src, dst in [("6", "7-9"), ("10", "11-13"), ("14", "15-17")]:
        draw_arrow(ax, pos[src], pos[dst], r1=R, r2=R)

    # Merge left branches cleanly into (18,19) via clean left channels (zero overlaps)
    # 15-17 -> 18,19 (direct diagonal)
    draw_arrow(ax, pos["15-17"], pos["18,19"], r1=R, r2=R)

    # 11-13 -> left lane x = -2.10 -> into left of 18,19
    m_left = (pos["18,19"][0] - R, pos["18,19"][1] + 0.04)
    draw_polyline_arrow(ax, [
        (pos["11-13"][0] - R, pos["11-13"][1]),
        (x_off - 2.08, pos["11-13"][1]),
        (x_off - 2.08, pos["18,19"][1] + 0.04),
        m_left,
    ])

    # 7-9 -> outer left lane x = -2.42 -> into bottom-left of 18,19
    m_bl = (pos["18,19"][0] - R * 0.85, pos["18,19"][1] - R * 0.52)
    draw_polyline_arrow(ax, [
        (pos["7-9"][0] - R, pos["7-9"][1]),
        (x_off - 2.42, pos["7-9"][1]),
        (x_off - 2.42, pos["18,19"][1] - R * 0.52),
        m_bl,
    ])


def save_parse_versions():
    # Version A: With code on left (Hình 6.3 layout)
    fig, ax = plt.subplots(figsize=(10.5, 6.6), dpi=300)
    ax.set_xlim(0.0, 12.6)
    ax.set_ylim(-0.35, 9.05)
    ax.set_aspect("equal")
    ax.axis("off")

    y_top = 8.45
    line_step = 0.355
    for idx, line in enumerate(PARSE_CODE):
        ax.text(
            0.15, y_top - idx * line_step, line,
            ha="left", va="center", fontsize=8.4, color="#111111", family="monospace",
        )

    render_parse_cfg(ax, x_off=10.45)

    fig.savefig("report/figures/cfg_parse_with_code.pdf", bbox_inches="tight", pad_inches=0.08)
    fig.savefig("report/figures/cfg_parse_with_code.png", bbox_inches="tight", pad_inches=0.08, dpi=300)
    plt.close(fig)

    # Version B: CFG only (no code)
    fig, ax = plt.subplots(figsize=(3.6, 6.6), dpi=300)
    ax.set_xlim(-2.75, 2.05)
    ax.set_ylim(-0.35, 9.05)
    ax.set_aspect("equal")
    ax.axis("off")

    render_parse_cfg(ax, x_off=0.0)

    fig.savefig("report/figures/cfg_parse_only.pdf", bbox_inches="tight", pad_inches=0.08)
    fig.savefig("report/figures/cfg_parse_only.png", bbox_inches="tight", pad_inches=0.08, dpi=300)
    plt.close(fig)


# ============================================================================
# 2. receivefs.Normalize(name string, allowRoot bool)
# ============================================================================
NORMALIZE_CODE = [
    "func Normalize(name string, allowRoot bool) (string, error) {",
    " 1. if !utf8.ValidString(name) {",
    " 2.     return \"\", ErrUnsafePath",
    "    }",
    " 3. name = strings.ReplaceAll(name, \"\\\\\", \"/\")",
    " 4. if name == \"\" || name == \".\" {",
    " 5.     if allowRoot {",
    " 6.         return \".\", nil",
    "        }",
    " 7.     return \"\", ErrUnsafePath",
    "    }",
    " 8. if strings.HasPrefix(name, \"/\") || hasWindowsVolume(name) {",
    " 9.     return \"\", ErrUnsafePath",
    "    }",
    "10. components := strings.Split(name, \"/\")",
    "11. normalized := make([]string, 0, len(components))",
    "12. for _, component := range components {",
    "13.     if component == \"\" || component == \".\" {",
    "14.         continue",
    "        }",
    "15.     if component == \"..\" {",
    "16.         return \"\", ErrUnsafePath",
    "        }",
    "17.     component = norm.NFC.String(component)",
    "18.     if err := validateComponent(component); err != nil {",
    "19.         return \"\", ErrUnsafePath",
    "        }",
    "20.     if ForbiddenComponent(component) {",
    "21.         return \"\", ErrSensitivePath",
    "        }",
    "22.     normalized = append(normalized, component)",
    "    }",
    "23. if len(normalized) == 0 {",
    "24.     if allowRoot {",
    "25.         return \".\", nil",
    "        }",
    "26.     return \"\", ErrUnsafePath",
    "    }",
    "27. return strings.Join(normalized, \"/\"), nil",
    "}",
]


def render_normalize_cfg(ax, x_off=0.0):
    R = 0.30
    R_START = 0.13
    R_END = 0.21

    pos = {
        "S":     (x_off + 0.0,  15.65),
        "1":     (x_off + 0.0,  14.85),
        "2":     (x_off + 1.35, 14.85),
        "3":     (x_off + 0.0,  13.95),
        "4":     (x_off + 0.0,  13.05),
        "5":     (x_off + 1.35, 13.05),
        "6":     (x_off + 2.30, 13.45),
        "7":     (x_off + 2.30, 12.60),
        "8":     (x_off + 0.0,  11.90),
        "9":     (x_off + 1.35, 11.90),
        "10,11": (x_off + 0.0,  10.95),
        "12":    (x_off + 0.0,  10.00),
        "13":    (x_off + 0.0,   9.05),
        "14":    (x_off - 1.20,  9.05),
        "15":    (x_off + 0.0,   8.10),
        "16":    (x_off + 1.35,  8.10),
        "17":    (x_off + 0.0,   7.15),
        "18":    (x_off + 0.0,   6.20),
        "19":    (x_off + 1.35,  6.20),
        "20":    (x_off + 0.0,   5.25),
        "21":    (x_off + 1.35,  5.25),
        "22":    (x_off + 0.0,   4.30),
        "23":    (x_off + 0.0,   3.05),
        "24":    (x_off + 1.35,  3.05),
        "25":    (x_off + 2.30,  3.45),
        "26":    (x_off + 2.30,  2.60),
        "27":    (x_off + 0.0,   1.75),
        "E":     (x_off + 0.0,   0.70),
    }

    draw_start(ax, *pos["S"], r=R_START)
    draw_end(ax, *pos["E"], r_outer=R_END, r_inner=0.12)

    for key in [
        "1", "2", "3", "4", "5", "6", "7", "8", "9", "10,11",
        "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22",
        "23", "24", "25", "26", "27",
    ]:
        fs = 6.6 if len(key) >= 4 else 8.4
        draw_node(ax, *pos[key], key, r=R, fontsize=fs)

    # Vertical main spine
    spine = [
        ("S", "1", R_START, R),
        ("1", "3", R, R),
        ("3", "4", R, R),
        ("4", "8", R, R),
        ("8", "10,11", R, R),
        ("10,11", "12", R, R),
        ("12", "13", R, R),
        ("13", "15", R, R),
        ("15", "17", R, R),
        ("17", "18", R, R),
        ("18", "20", R, R),
        ("20", "22", R, R),
        ("23", "27", R, R),
        ("27", "E", R, R_END),
    ]
    for a, b, r1, r2 in spine:
        draw_arrow(ax, pos[a], pos[b], r1=r1, r2=r2)

    # Right true branches
    for a, b in [("1", "2"), ("4", "5"), ("5", "6"), ("5", "7"), ("8", "9"),
                 ("15", "16"), ("18", "19"), ("20", "21"),
                 ("23", "24"), ("24", "25"), ("24", "26")]:
        draw_arrow(ax, pos[a], pos[b], r1=R, r2=R)

    # Left continue branch inside loop: 13 -> 14 -> back up to 12
    draw_arrow(ax, pos["13"], pos["14"], r1=R, r2=R)
    draw_polyline_arrow(ax, [
        (pos["14"][0], pos["14"][1] + R),
        (pos["14"][0], pos["12"][1] - 0.10),
        (pos["12"][0] - R * 0.94, pos["12"][1] - 0.10),
    ])

    # Loop back-edge: 22 -> left lane (x = -1.78) -> back up to 12
    draw_polyline_arrow(ax, [
        (pos["22"][0] - R, pos["22"][1]),
        (x_off - 1.78, pos["22"][1]),
        (x_off - 1.78, pos["12"][1] + 0.08),
        (pos["12"][0] - R * 0.96, pos["12"][1] + 0.08),
    ])

    # Loop exit edge (while-loop false branch): 12 -> outer left lane (x = -2.28) -> down to 23
    draw_polyline_arrow(ax, [
        (pos["12"][0] - R * 0.72, pos["12"][1] + R * 0.69),
        (x_off - 2.28, pos["12"][1] + R * 0.69),
        (x_off - 2.28, pos["23"][1]),
        (pos["23"][0] - R, pos["23"][1]),
    ])

    # Right return collector bus (clean vertical spine at x = +3.10 -> into right side of End)
    bus_x = x_off + 3.12
    # Vertical bus line from y of node 2 down to y of End
    ax.plot([bus_x, bus_x], [pos["2"][1], pos["E"][1]], color="black", linewidth=1.15, zorder=4)
    # Connect every early-return node horizontally to the bus
    for key in ["2", "6", "7", "9", "16", "19", "21", "25", "26"]:
        ax.plot([pos[key][0] + R, bus_x], [pos[key][1], pos[key][1]], color="black", linewidth=1.15, zorder=4)
    # Final arrow from bus into End bullseye
    ax.add_patch(FancyArrowPatch(
        (bus_x, pos["E"][1]), (pos["E"][0] + R_END, pos["E"][1]),
        arrowstyle="-|>,head_length=5.5,head_width=3.2", color="black", linewidth=1.15,
        shrinkA=0, shrinkB=0, zorder=4,
    ))


def save_normalize_versions():
    # Version A: With code on left
    fig, ax = plt.subplots(figsize=(10.6, 10.8), dpi=300)
    ax.set_xlim(0.0, 14.8)
    ax.set_ylim(0.25, 16.05)
    ax.set_aspect("equal")
    ax.axis("off")

    y_top = 15.60
    line_step = 0.382
    for idx, line in enumerate(NORMALIZE_CODE):
        ax.text(
            0.12, y_top - idx * line_step, line,
            ha="left", va="center", fontsize=8.0, color="#111111", family="monospace",
        )

    render_normalize_cfg(ax, x_off=11.35)

    fig.savefig("report/figures/cfg_normalize_with_code.pdf", bbox_inches="tight", pad_inches=0.08)
    fig.savefig("report/figures/cfg_normalize_with_code.png", bbox_inches="tight", pad_inches=0.08, dpi=300)
    plt.close(fig)

    # Version B: CFG only (no code)
    fig, ax = plt.subplots(figsize=(4.3, 10.8), dpi=300)
    ax.set_xlim(-2.60, 3.45)
    ax.set_ylim(0.25, 16.05)
    ax.set_aspect("equal")
    ax.axis("off")

    render_normalize_cfg(ax, x_off=0.0)

    fig.savefig("report/figures/cfg_normalize_only.pdf", bbox_inches="tight", pad_inches=0.08)
    fig.savefig("report/figures/cfg_normalize_only.png", bbox_inches="tight", pad_inches=0.08, dpi=300)
    plt.close(fig)


def main():
    os.makedirs("report/figures", exist_ok=True)
    save_parse_versions()
    save_normalize_versions()
    print("Generated 4 CFG figures (PDF + PNG) in report/figures/:")
    for name in [
        "cfg_parse_with_code",
        "cfg_parse_only",
        "cfg_normalize_with_code",
        "cfg_normalize_only",
    ]:
        print(f"  - report/figures/{name}.pdf / .png")


if __name__ == "__main__":
    main()
