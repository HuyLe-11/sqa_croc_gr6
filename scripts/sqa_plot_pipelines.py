#!/usr/bin/env python3
"""
Generate integration pipeline diagrams for each of the 5 User Stories (US-1..US-5):
    Đầu vào  --->  Danh sách hàm (theo tầng tích hợp)  --->  Kết quả kỳ vọng (EO)

Outputs vector PDF (for LaTeX/TexPage/Overleaf) and 300-DPI PNG (for visual inspection).
"""

import os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, FancyArrowPatch


def draw_box(ax, x, y, w, h, title, body_lines, fc, ec, title_color="#0f172a",
             body_color="#1e293b", title_size=8.6, body_size=7.4, mono_body=False):
    ax.add_patch(FancyBboxPatch(
        (x, y), w, h,
        boxstyle="round,pad=0.04,rounding_size=0.14",
        facecolor=fc, edgecolor=ec, linewidth=1.35, zorder=3,
    ))
    # Header bar
    hdr_h = 0.42
    ax.add_patch(FancyBboxPatch(
        (x, y + h - hdr_h), w, hdr_h,
        boxstyle="round,pad=0.04,rounding_size=0.12",
        facecolor=ec, edgecolor=ec, linewidth=0.8, zorder=4,
    ))
    ax.text(
        x + w / 2, y + h - hdr_h / 2, title,
        ha="center", va="center", fontsize=title_size, fontweight="bold",
        color="white", family="sans-serif", zorder=5,
    )
    if body_lines:
        body_y_top = y + h - hdr_h - 0.14
        body_y_bot = y + 0.10
        span = body_y_top - body_y_bot
        n = len(body_lines)
        for i, line in enumerate(body_lines):
            cy = body_y_top - span * (i + 0.5) / n
            ax.text(
                x + 0.14, cy, line,
                ha="left", va="center", fontsize=body_size,
                color=body_color, family="monospace" if mono_body else "sans-serif",
                zorder=5,
            )


def draw_func_step(ax, x, y, w, h, func_name, layer_tag, subtext=None, fc="#eff6ff", ec="#1d4ed8"):
    ax.add_patch(FancyBboxPatch(
        (x, y), w, h,
        boxstyle="round,pad=0.03,rounding_size=0.11",
        facecolor=fc, edgecolor=ec, linewidth=1.25, zorder=4,
    ))
    # Layer badge at top-right
    badge_w = 0.62 if len(layer_tag) <= 4 else 0.92
    ax.add_patch(FancyBboxPatch(
        (x + w - badge_w - 0.06, y + h - 0.27), badge_w, 0.22,
        boxstyle="round,pad=0.01,rounding_size=0.05",
        facecolor=ec, edgecolor=ec, linewidth=0.5, zorder=5,
    ))
    ax.text(
        x + w - badge_w / 2 - 0.06, y + h - 0.16, layer_tag,
        ha="center", va="center", fontsize=6.4, fontweight="bold",
        color="white", family="sans-serif", zorder=6,
    )
    if subtext:
        ax.text(
            x + 0.12, y + h * 0.56, func_name,
            ha="left", va="center", fontsize=7.6, fontweight="bold",
            color="#0f172a", family="monospace", zorder=6,
        )
        ax.text(
            x + 0.12, y + h * 0.22, subtext,
            ha="left", va="center", fontsize=6.6,
            color="#475569", family="sans-serif", zorder=6,
        )
    else:
        ax.text(
            x + 0.12, y + h * 0.45, func_name,
            ha="left", va="center", fontsize=7.6, fontweight="bold",
            color="#0f172a", family="monospace", zorder=6,
        )


def draw_arrow(ax, p1, p2, color="#334155", lw=1.45, ls="-", rad=0.0, label=None, label_pos=None):
    ax.add_patch(FancyArrowPatch(
        p1, p2,
        connectionstyle=f"arc3,rad={rad}",
        arrowstyle="-|>,head_length=6.0,head_width=3.5",
        color=color, linewidth=lw, linestyle=ls,
        shrinkA=2, shrinkB=2, zorder=5,
    ))
    if label and label_pos:
        ax.text(
            label_pos[0], label_pos[1], label,
            ha="center", va="center", fontsize=6.7, fontweight="bold",
            color=color,
            bbox=dict(boxstyle="round,pad=0.14", facecolor="white", edgecolor="none", alpha=0.88),
            zorder=6,
        )


def render_pipeline(filename, heading, inputs, steps, outputs, height=3.8):
    """
    Generic clean 3-column horizontal pipeline:
      [Đầu vào]  --->  [Danh sách hàm tích hợp (xếp dọc theo thứ tự gọi)]  --->  [Kết quả kỳ vọng (EO)]
    """
    fig, ax = plt.subplots(figsize=(11.4, height), dpi=300)
    H = height * 1.15
    ax.set_xlim(0.0, 13.4)
    ax.set_ylim(0.0, H + 0.55)
    ax.axis("off")

    # Title
    ax.text(
        6.7, H + 0.28, heading,
        ha="center", va="center", fontsize=10.2, fontweight="bold",
        color="#0f172a", family="sans-serif",
    )

    pad_y = 0.22
    col_h = H - 0.32

    # 1. Left column: Đầu vào
    in_x, in_w = 0.15, 3.25
    draw_box(
        ax, in_x, pad_y, in_w, col_h,
        "ĐẦU VÀO (INPUT)", inputs,
        fc="#f0fdf4", ec="#15803d", body_size=7.3,
    )

    # 2. Center column container: Danh sách hàm tích hợp
    mid_x, mid_w = 4.15, 5.05
    ax.add_patch(FancyBboxPatch(
        (mid_x, pad_y), mid_w, col_h,
        boxstyle="round,pad=0.04,rounding_size=0.14",
        facecolor="#f8fafc", edgecolor="#1d4ed8", linewidth=1.35, zorder=2,
    ))
    hdr_h = 0.42
    ax.add_patch(FancyBboxPatch(
        (mid_x, pad_y + col_h - hdr_h), mid_w, hdr_h,
        boxstyle="round,pad=0.04,rounding_size=0.12",
        facecolor="#1d4ed8", edgecolor="#1d4ed8", linewidth=0.8, zorder=3,
    ))
    ax.text(
        mid_x + mid_w / 2, pad_y + col_h - hdr_h / 2,
        "PIPELINE HÀM TÍCH HỢP (BOTTOM-UP)",
        ha="center", va="center", fontsize=8.4, fontweight="bold",
        color="white", zorder=4,
    )

    n = len(steps)
    inner_top = pad_y + col_h - hdr_h - 0.14
    inner_bot = pad_y + 0.12
    gap = 0.18
    step_h = (inner_top - inner_bot - gap * (n - 1)) / n
    step_w = mid_w - 0.32
    step_x = mid_x + 0.16

    for i, (fn_name, layer, sub, fc, ec) in enumerate(steps):
        sy = inner_top - (i + 1) * step_h - i * gap
        draw_func_step(ax, step_x, sy, step_w, step_h, fn_name, layer, sub, fc=fc, ec=ec)
        if i < n - 1:
            next_sy_top = inner_top - (i + 1) * step_h - (i + 1) * gap
            draw_arrow(
                ax,
                (step_x + step_w / 2, sy),
                (step_x + step_w / 2, next_sy_top),
                color="#475569", lw=1.15,
            )

    # 3. Right column: Kết quả kỳ vọng (EO)
    out_x, out_w = 9.95, 3.30
    draw_box(
        ax, out_x, pad_y, out_w, col_h,
        "KẾT QUẢ KỲ VỌNG (EO)", outputs,
        fc="#fff7ed", ec="#c2410c", body_size=7.3,
    )

    # Big connecting arrows: Input -> Pipeline -> EO
    mid_y = pad_y + col_h / 2
    draw_arrow(ax, (in_x + in_w + 0.05, mid_y), (mid_x - 0.05, mid_y), color="#15803d", lw=2.0)
    draw_arrow(ax, (mid_x + mid_w + 0.05, mid_y), (out_x - 0.05, mid_y), color="#c2410c", lw=2.0)

    os.makedirs("report/figures", exist_ok=True)
    pdf_path = f"report/figures/{filename}.pdf"
    png_path = f"report/figures/{filename}.png"
    fig.savefig(pdf_path, bbox_inches="tight", pad_inches=0.07)
    fig.savefig(png_path, bbox_inches="tight", pad_inches=0.07, dpi=300)
    plt.close(fig)
    print(f"Saved: {pdf_path} / {png_path}")


def main():
    # US-1: Gửi và nhận tệp tin đơn lẻ
    render_pipeline(
        "pipeline_us1",
        "Pipeline tích hợp US-1: Gửi và nhận một tệp tin đơn lẻ",
        inputs=[
            "• Tệp nhị phân nguồn:",
            "  128 KiB + 37 B (L6), ~72 KB (CLI)",
            "• Mã trao đổi (CROC_SECRET)",
            "• Địa chỉ & mật khẩu Relay",
            "• Đường cong PAKE P-384",
        ],
        steps=[
            ("codephrase.Parse(secret)", "L0", "Tách RoomName (SHA-256) và PAKEPassphrase", "#ecfdf5", "#047857"),
            ("tcp.ConnectToTCPServer(...)", "L5", "Xác thực mật khẩu Relay & ghép cặp phòng", "#faf5ff", "#7e22ce"),
            ("pakekey.Init / Derive(...)", "L0", "Bắt tay PAKE & sinh khóa AES-GCM 32 byte", "#ecfdf5", "#047857"),
            ("message.Send / Decode(...)", "L4", "Nén Deflate + mã hóa AES-GCM qua comm", "#fff7ed", "#c2410c"),
            ("croc.Send / Receive + cli.Run", "L6-L8", "Truyền các chunk song song & ghi tệp đích", "#fef2f2", "#b91c1c"),
        ],
        outputs=[
            "• Hai đầu cuối ghép phòng thành công",
            "• Bản tin mã hóa xác thực đúng khóa;",
            "  sai khóa bị từ chối (Phụ)",
            "• Tệp nhận khớp byte-by-byte (L6)",
            "• Trùng mã băm SHA-256 & mã thoát 0",
        ],
        height=4.35,
    )

    # US-2: Truyền tiếp tệp tin bị gián đoạn (Resume)
    render_pipeline(
        "pipeline_us2",
        "Pipeline tích hợp US-2: Truyền tiếp tệp tin bị gián đoạn (Resume)",
        inputs=[
            "• Tệp nguồn 256 KiB (8 chunk × 32 KiB)",
            "• Tệp đích dở 50% trên đĩa:",
            "  128 KiB đầu ≠ 0, 128 KiB sau = 0",
            "• Chế độ nhận:",
            "  - Chính: Overwrite=true / --overwrite",
            "  - Phụ: Overwrite=false, nhập \"n\"",
        ],
        steps=[
            ("croc.updateIfRecipientHasFileInfo()", "L6", "Phát hiện tệp đích đã tồn tại cùng kích thước", "#fef2f2", "#b91c1c"),
            ("utils.MissingChunksFile(...)", "L1", "Quét khối byte 0 → xác định 4 chunk cuối thiếu", "#eff6ff", "#1d4ed8"),
            ("croc.askReceiveOverwrite(...)", "L6", "Hỏi xác nhận Resume (50.0%)? hoặc tự chấp nhận", "#fef2f2", "#b91c1c"),
            ("croc.Send / Receive (Resume)", "L6-L8", "Chính: chỉ gửi 4 chunk thiếu | Phụ: bỏ qua tệp", "#fff7ed", "#c2410c"),
        ],
        outputs=[
            "• Chính (Chấp nhận Resume):",
            "  CurrentFileChunkRanges =",
            "  [32768, 131072, 4] (chỉ kéo nửa sau)",
            "  Tệp 256 KiB khớp byte & SHA-256",
            "• Phụ (Từ chối \"n\"):",
            "  Bỏ qua tệp, giữ nguyên tệp dở 50%",
        ],
        height=4.05,
    )

    # US-3: Gửi và nhận thư mục nhiều cấp
    render_pipeline(
        "pipeline_us3",
        "Pipeline tích hợp US-3: Gửi và nhận thư mục nhiều cấp",
        inputs=[
            "• Cây thư mục nguồn gồm:",
            "  - Tệp rỗng (0 byte)",
            "  - Tệp văn bản trong thư mục con",
            "  - Thư mục con rỗng (empty_dir)",
            "• Cờ thư mục đích --out (CLI)",
        ],
        steps=[
            ("croc.GetFilesInfo(paths, ...)", "L6", "Duyệt cây thư mục, tách danh sách thư mục rỗng", "#fef2f2", "#b91c1c"),
            ("receivefs.ValidateEntries / Normalize", "L0", "Chuẩn hóa đường dẫn & kiểm tra xung đột tên", "#ecfdf5", "#047857"),
            ("message.Send / Decode (FileInfo)", "L4", "Trao đổi danh sách manifest đã nén & mã hóa", "#fff7ed", "#c2410c"),
            ("croc.Send / Receive + cli (--out)", "L6-L8", "Tạo cây thư mục, tệp 0 B & ghi tệp tại --out", "#eff6ff", "#1d4ed8"),
        ],
        outputs=[
            "• Cây thư mục đích khớp hoàn toàn",
            "• Tệp rỗng 0 byte tồn tại đúng vị trí",
            "• Thư mục con rỗng được tái tạo (Phụ)",
            "• Nội dung mọi tệp lồng cấp nguyên vẹn",
            "• Xuất đúng vào thư mục --out (CLI)",
        ],
        height=3.95,
    )

    # US-4: Gửi văn bản nhanh & kiểm soát ghi đè tệp
    render_pipeline(
        "pipeline_us4",
        "Pipeline tích hợp US-4: Gửi văn bản nhanh (--text) và ghi đè tệp (--overwrite)",
        inputs=[
            "• Chính: chuỗi --text \"Hello...\"",
            "• Phụ 1: tệp đích cũ (old-version-v1)",
            "  + tệp gửi mới (new-version-v2)",
            "  + cờ --overwrite",
            "• Phụ 2: cờ --version",
        ],
        steps=[
            ("cli.RunContext(ctx)", "L7-L8", "Phân tích cờ --text, --overwrite, --version", "#f1f5f9", "#334155"),
            ("croc.processSenderInfo(info)", "L6", "Xác thực offer văn bản / mở chế độ stdout", "#fef2f2", "#b91c1c"),
            ("croc.Send / Receive", "L6", "Truyền payload mã hóa qua Relay cục bộ", "#fff7ed", "#c2410c"),
            ("stdout / ghi đè tệp đích", "L7-L8", "In chuỗi ra stdout hoặc ghi đè tệp cũ v1 → v2", "#eff6ff", "#1d4ed8"),
        ],
        outputs=[
            "• Chính (--text): stdout bên nhận",
            "  chứa đúng chuỗi văn bản đã gửi",
            "• Phụ (--overwrite): tệp đích thay thế",
            "  trọn vẹn bằng new-version-v2",
            "• Phụ (--version): thoát mã 0,",
            "  in đúng chuỗi croc version ...",
        ],
        height=3.95,
    )

    # US-5: Xử lý ngoại lệ và bảo mật phiên truyền
    render_pipeline(
        "pipeline_us5",
        "Pipeline tích hợp US-5: Xử lý ngoại lệ và các chốt chặn bảo mật theo tầng",
        inputs=[
            "• Tệp thiếu / mã < 6 ký tự / mã argv",
            "• Sai mật khẩu Relay",
            "• Vượt giới hạn WithMaxRoomsOpen(1)",
            "• Hết hạn context (250 ms)",
            "• Gói bundle > 16 KiB / JSON hỏng",
            "• Manifest leo cấp ../../outside",
        ],
        steps=[
            ("cli.Run (Chính sách UNIX)", "L7-L8", "Chặn mã trên argv (yêu cầu CROC_SECRET), lỗi tệp", "#f1f5f9", "#334155"),
            ("codephrase.Parse & message.Decode", "L0/L4", "Chặn mã < 6 B; chặn bundle > 16 KiB / JSON lỗi", "#fff7ed", "#c2410c"),
            ("tcp.Connect / WithMaxRoomsOpen", "L5", "Từ chối sai mật khẩu; đẩy phòng cũ nhất (LRU)", "#faf5ff", "#7e22ce"),
            ("croc.NewCtx / processSenderInfo", "L6", "Hủy kết nối sau 250 ms; gọi receivefs.Normalize", "#fef2f2", "#b91c1c"),
        ],
        outputs=[
            "• Mã thoát ≠ 0; hiện hướng dẫn",
            "  dùng CROC_SECRET trên UNIX",
            "• Trả ErrMessageTooLarge / từ chối",
            "  sai mật khẩu; tổng phòng = 1 (LRU)",
            "• Thoát sạch khi timeout 250 ms",
            "• Chặn ../../outside trước khi ghi đĩa",
        ],
        height=4.15,
    )


if __name__ == "__main__":
    main()
