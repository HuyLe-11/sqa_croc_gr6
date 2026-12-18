# SQA Project Handoff — `croc v11` Functional Testing

Tài liệu này tổng hợp toàn bộ tiến độ, quy ước bắt buộc, kiến trúc bộ test, chi tiết cách gọi hàm của 5 User Story, số liệu thực nghiệm và các việc có thể làm tiếp để đồng nghiệp hoặc AI agent tiếp nhận làm việc ngay mà không mất ngữ cảnh.

- **Repository:** `/Users/huyle/Documents/UET/sqa/14/croc` (`github.com/schollz/croc/v11`)
- **Môi trường đã chạy thực nghiệm:** macOS arm64, Go `1.27.4`, Python 3 + `uv` (`/Users/huyle/.local/bin/uv`) cho `matplotlib`.
- **Trạng thái kiểm thử hiện tại:** **94/94 test cases PASS (100%)** trong **8.21s**. Không sửa đổi bất kỳ mã nguồn hay file `*_test.go` gốc nào của dự án.

---

## 1. Quy ước & Ràng buộc bắt buộc (Đọc kỹ trước khi sửa bất kỳ gì)

1. **Tổ chức mã kiểm thử:**
   - Toàn bộ test mới đặt trong các tệp `*_sqa_test.go` tách biệt với prefix hàm `TestSQA_*` (để chạy độc lập bằng `go test -run TestSQA` và tách riêng số liệu độ phủ khỏi test gốc).
2. **Phạm vi kiểm thử:**
   - **Chỉ làm kiểm thử chức năng** (Unit, Integration, System E2E), không làm benchmark/load test.
3. **Chuẩn lý thuyết Hộp đen (BVA vs. ECT):**
   - **BVA (Boundary Value Analysis)** **CHỈ áp dụng cho tham số đầu vào kiểu số** có miền giá trị có thứ tự (`relayCount`, `relayIndex`, `maxOutputSize`, `level`, `maxRoomsOpen`). **Tuyệt đối không dùng BVA cho `string` hoặc `[]byte`.**
   - **ECT (Equivalence Class Testing)** áp dụng cho đầu vào chuỗi, mảng byte, cờ boolean, struct; **bắt buộc nêu rõ tiêu chí phân hoạch** (lớp hợp lệ vs. lớp không hợp lệ) trước khi sinh ca kiểm thử và Expected Output (EO).
4. **Chuẩn đồ thị CFG (White-box C2):**
   - Vẽ đúng ký hiệu giáo trình SQA UET (Hình 6.1–6.3):
     - Điểm xuất phát: chấm tròn đen đặc (`●`).
     - Khối xử lý / Điểm quyết định / Điểm nối: **hình tròn trắng viền đen** chứa số dòng câu lệnh (ví dụ `1`, `3-5`, `18,19`) — **không dùng hình thoi hay hộp màu**.
     - Điểm kết thúc: hình tròn đồng tâm (`◉`).
   - Mỗi hàm cần CFG có **2 bản**: 1 bản có mã nguồn đánh số bên trái (`*_with_code.pdf/.png`) và 1 bản chỉ có đồ thị (`*_only.pdf/.png`).
5. **Quy ước viết báo cáo LaTeX:**
   - **KHÔNG cần compile lại PDF** (nhóm đã upload dự án lên **TexPage**; chỉ cập nhật file `.tex`, hình ảnh trong `report/figures/`, và đồng bộ vào `overleaf/`).
   - **Không chèn đường dẫn hoặc tên tệp mã nguồn** (kiểu `abc.py`, `src/.../foo_sqa_test.go`) trong nội dung văn xuôi của báo cáo; ưu tiên gọi tên **package, module, hàm**.
   - Áp dụng hướng dẫn viết tự nhiên trong `anti-ai-slop-writing/skills/anti-ai-slop-writing/SKILL.md` (tránh các từ sáo AI, tránh câu lặp độ dài đều nhau, tránh gạch ngang dài `---` dày đặc, không liệt kê kiểu "Thứ nhất... Thứ hai... Cuối cùng...").
   - Cấu trúc báo cáo 5 mục hiện tại trong `report/main.tex`:
     1. Giới thiệu `croc` và kiến trúc các module, package (kèm Hình 1 vẽ bằng Python).
     2. Kiểm thử hộp đen các hàm entrypoint (ECT và BVA — tất cả bảng có cột `Kết quả: Pass`, riêng bảng BVA `codephrase` dùng cột `Tên hàm (inputs)`).
     3. Kiểm thử hộp trắng theo CFG và độ phủ nhánh (dùng lại 5 hàm lõi ở Mục 2, giải thích 4 chỉ số `Khối CFG (C2)`, `Câu lệnh (C1)`, `C2 khả thi`, `C2 toàn module`).
     4. Năm User Story chính (có mục 4.1 giải thích tích hợp Bottom-Up & cách tạo test case, từng US có bảng test case kèm cột `Tiêu chí` Chính/Phụ + `Kết quả` Pass + hình pipeline tích hợp vẽ bằng Python).
     5. Kết luận.

---

## 2. Bản đồ toàn bộ tệp đã tạo

### A. Bộ test tự động (`*_sqa_test.go`)
| Tầng | File | Số TC | Nội dung chính |
|---|---|---:|---|
| Unit (L0) | `src/codephrase/codephrase_sqa_test.go` | 16 | `Parse` (ECT + C2), `RelayIndex` & `GenerateForRelay` (BVA số học), `ParseSSH`, nhánh lỗi entropy |
| Unit (L0) | `src/crypt/crypt_sqa_test.go` | 7 | `New`, `NewArgon2`, `NewAESGCM`, `Encrypt`/`Decrypt`, `EncryptAEADTo`, `DecryptAEAD`, `DecryptAEADInPlace`, ChaCha20 |
| Unit (L0) | `src/pakekey/pakekey_sqa_test.go` | 12 | `Identities`, `Init` (full peer PAKE handshake), `Derive`, `Confirm` |
| Unit (L0) | `src/receivefs/receivefs_sqa_test.go` | 33 | `Normalize`, `NormalizeSymlinkTarget`, `ForbiddenComponent`, `ValidateEntries` (UTF-8, Windows devices, `.ssh`/`SSH~1`, NFC/NFD, symlink depth/size) |
| Unit (L1) | `src/compress/compress_sqa_test.go` | 6 | `Decompress`/`DecompressTo` (BVA `maxOutputSize`), `CompressWithOption` (BVA `level` trong `[-2, 9]`), `CompressTo`, luồng flate hỏng |
| Integration (L4) | `src/message/message_sqa_test.go` | 3 | `Send`/`Encode`/`Decode`/`DecodeWithLimit` ghép `comm`+`compress`+`crypt`+`bundle` qua `net.Pipe()` |
| Integration (L5) | `src/tcp/tcp_sqa_test.go` | 3 | Relay TCP thật trên `127.0.0.1`: ghép phòng, sai mật khẩu, `WithMaxRoomsOpen` (LRU eviction) |
| Integration (L6) | `src/croc/croc_sqa_test.go` | 7 | Truyền file nhị phân, thư mục lồng cấp + file/folder rỗng, Resume (chấp nhận & từ chối), mã ngắn, timeout `context`, manifest traversal |
| System E2E (L7–L8) | `main_sqa_test.go` | 7 | Chạy trực tiếp binary `./croc` (`relay`, `send`, nhận): file SHA-256, folder `--out`, `--text`, `--overwrite`, `--version`, Resume CLI, ngoại lệ & chính sách `CROC_SECRET` |

### B. Công cụ Python & Dữ liệu thực nghiệm
- `scripts/sqa_depgraph.py`: Chạy `go list -json ./...`, phân tích 37 package (DAG 9 tầng L0–L8), tính `Fan-In`/`Fan-Out`, xuất `report/artifacts/depgraph.json` và `report/artifacts/depgraph.dot`.
- `scripts/sqa_run_experiments.py`: Chạy toàn bộ 9 nhóm test (`go test -json -count=1 -run TestSQA -covermode=count`), tính C1 (Statement) & C2 (CFG Basic Block), lưu vào `report/artifacts/experiment_results.json` và các `report/artifacts/cover_*.out`.
- `scripts/sqa_plot_depgraph.py`: Đọc `depgraph.json`, `assert` kiểm chứng 21 cạnh import thật, vẽ Hình 1 (`report/figures/depgraph.pdf` & `.png`).
- `scripts/sqa_plot_cfg.py`: Vẽ 4 hình CFG chuẩn giáo trình UET (`cfg_parse_with_code`, `cfg_parse_only`, `cfg_normalize_with_code`, `cfg_normalize_only` — mỗi hình có cả `.pdf` & `.png`).
- `scripts/sqa_plot_pipelines.py`: Vẽ 5 sơ đồ pipeline tích hợp cho US-1..US-5 (`pipeline_us1`..`pipeline_us5` — cả `.pdf` & `.png`).

### C. Tài liệu LaTeX & Gói Overleaf/TexPage
- `report/main.tex`: Báo cáo hoàn chỉnh mới nhất (đã cập nhật đầy đủ 5 mục, 5 hình pipeline, 4 hình CFG, cột `Kết quả` cho bảng hộp đen, cột `Tiêu chí` Chính/Phụ cho bảng US, giải thích 4 khái niệm độ phủ, Kết luận).
- `report/blackbox_tables.tex`: File `.tex` tách riêng **chỉ chứa mã 6 bảng kiểm thử hộp đen** (đã có cột `Kết quả: Pass` và bảng BVA `codephrase` đã đổi sang cột `Tên hàm (inputs)`).
- `report/slides.tex`: Bộ slide Beamer 11 trang 16:9 (**Lưu ý:** đã cập nhật đến mốc CFG mới + BVA/ECT chuẩn, **chưa** cập nhật 5 hình `pipeline_us*.pdf` và cột `Tiêu chí` mới nhất từ lượt gần đây — xem Mục 7).
- `overleaf/report/` & `overleaf/croc_sqa_report_overleaf.zip`: Đã đồng bộ mới nhất theo `report/main.tex`, `blackbox_tables.tex` và toàn bộ 10 hình `.pdf` (`depgraph`, 4 `cfg_*`, 5 `pipeline_us*`).
- `overleaf/slides/` & `overleaf/croc_sqa_slides_overleaf.zip`: Đồng bộ theo `report/slides.tex` hiện tại.

---

## 3. Phân tích phụ thuộc & Kết quả thực nghiệm (94/94 PASS)

Đồ thị phụ thuộc nội bộ gồm **37 package**, không chu trình, phân thành **9 tầng L0 → L8**:
- **L0 (18 lá):** `logger` (FanIn=12), `codephrase` (4), `receivefs` (4), `crypt` (3), `pakekey` (3), `bundle` (2), ...
- **L1:** `utils` → `{codephrase, logger, receivefs, termui}`; `compress` → `{logger}`.
- **L2:** `models` → `{logger, utils}`.
- **L3:** `comm` → `{logger, models, utils}`.
- **L4:** `message` → `{bundle, comm, compress, crypt, logger}`.
- **L5:** `tcp` → `{comm, crypt, logger, message, redact}`.
- **L6:** `croc` → 16 package L0–L5.
- **L7:** `cli` → 17 package L0–L6.
- **L8:** `root` (`main`) → `{cli, utils}`.

### Kết quả độ phủ 5 hàm lõi (Unit White-box C2)
| Hàm mục tiêu | Package | Vị trí nguồn | Khối CFG (C2) | Câu lệnh (C1) | C2 khả thi | C2 toàn module | Nhánh chưa chạy (phòng thủ/dead code) |
|---|---|---|---:|---:|---:|---:|---|
| `codephrase.Parse` | `codephrase` | `src/codephrase/codephrase.go:241-269` | 9/9 (100.0%) | 19/19 (100.0%) | 100.0% | 93.3% (97/104) | Toàn module còn 5 nhánh `panic` nạp wordlist `//go:embed`, 1 nhánh phòng thủ `RelayIndex`, 1 nhánh backtrack `effWordSequence` |
| `crypt.DecryptAEAD` | `crypt` | `src/crypt/crypt.go:91-98` | 3/3 (100.0%) | 5/5 (100.0%) | 100.0% | 91.1% (41/45) | Toàn module còn 4 nhánh lỗi `crypto/rand.Read` |
| `pakekey.Derive` | `pakekey` | `src/pakekey/pakekey.go:82-134` | 14/16 (87.5%) | 23/25 (92.0%) | 100.0% | 93.5% (29/31) | 2 nhánh lỗi `HKDF-SHA256` (bất khả thi dưới trần 8160 B) |
| `receivefs.Normalize` | `receivefs` | `src/receivefs/path.go:55-95` | 23/23 (100.0%) | 27/27 (100.0%) | 100.0% | 99.0% (94/95) trên `path.go` | 1 nhánh dead code `hasWindowsVolume` kiểm tra `"//"` (dòng 178) bị che bởi `HasPrefix("/")` phía trước |
| `compress.DecompressTo` (+ `decompress`) | `compress` | `src/compress/compress.go:77-87, 104-136` | 5/5 (100.0%) / 18/19 (94.7%) | 6/6 (100.0%) / 23/25 (92.0%) | 100.0% | 86.8% (33/38) | 1 nhánh lỗi `decompressor.Reset` trên `bytes.Reader`; toàn module còn lỗi ghi `bytes.Buffer` trong RAM |

### Kết quả thực nghiệm theo tầng
| Mức | Package | Số TC | Đạt | Thời gian | C1 (Stmt) | C2 (Block) |
|---|---|---:|---:|---:|---:|---:|
| Unit (L0) | `src/codephrase` | 16 | 16 | 0.65 s | 95.0% (132/139) | 93.3% (97/104) |
| Unit (L0) | `src/crypt` | 7 | 7 | 0.54 s | 93.8% (60/64) | 91.1% (41/45) |
| Unit (L0) | `src/pakekey` | 12 | 12 | 0.46 s | 96.2% (50/52) | 93.5% (29/31) |
| Unit (L0) | `src/receivefs` (`path.go`) | 33 | 33 | 0.45 s | 99.1% (114/115) | 99.0% (94/95) |
| Unit (L1) | `src/compress` | 6 | 6 | 0.47 s | 88.9% (48/54) | 86.8% (33/38) |
| Integration (L4) | `src/message` | 3 | 3 | 0.56 s | 97.8% (44/45) | 97.1% (34/35) |
| Integration (L5) | `src/tcp` | 3 | 3 | 0.54 s | 50.6% (427/843) | 43.2% (218/504) |
| Integration (L6) | `src/croc` | 7 | 7 | 1.37 s | 39.5% (1831/4629) | 36.3% (1096/3023) |
| System E2E (L7–L8) | `./croc` CLI (`main`) | 7 | 7 | 3.17 s | Black-box E2E | Black-box E2E |
| **Tổng** | **9 nhóm** | **94** | **94** | **8.21 s** | **100% PASS** | |

---

## 4. Chi tiết cách gọi hàm & thiết lập kỹ thuật của 5 User Story

Phần này ghi rõ cách các bài test tích hợp (L4–L6) và hệ thống (L7–L8) gọi trực tiếp vào API/CLI của `croc` để agent khác có thể bảo trì, mở rộng hoặc thêm test case mới đúng chuẩn.

### US-1: Gửi và nhận một tệp tin đơn lẻ
- **Pipeline hàm:** `codephrase.Parse(secret)` → `tcp.ConnectToTCPServer(addr, pass, room)` → `pakekey.Init` / `Derive` → `message.Send` / `Decode` (gọi `compress` + `crypt` + `comm`) → `croc.Send` / `Receive` → `cli.Run` (`./croc`).
- **Chi tiết từng ca & cách gọi:**
  1. `TC-INT-MSG-01` (L4, **Phụ** — `src/message/message_sqa_test.go`):
     - Tạo kênh ảo `c1, c2 := net.Pipe()`.
     - Goroutine gọi `message.Send(comm.New(c1), nil, Message{Type: TypePAKE, Version: 2, ...})`.
     - Bên nhận đọc `raw, _ := comm.New(c2).Receive()` rồi gọi `message.Decode(nil, raw)`.
  2. `TC-INT-MSG-02` (L4, **Phụ** — `src/message/message_sqa_test.go`):
     - Sinh khóa `key, _, _ := crypt.New([]byte("integration-secret"), []byte("12345678"))` và `wrongKey`.
     - Gọi `message.Send(comm.New(c1), key, Message{Type: TypeFileInfo, ...})`.
     - Kiểm tra `message.Decode(wrongKey, raw)` trả lỗi và `message.Decode(key, raw)` giải mã khớp.
  3. `TC-INT-TCP-01` (L5, **Phụ** — `src/tcp/tcp_sqa_test.go`):
     - Khởi chạy relay thật: `_, address, stopServer := startConfiguredTestServer(t)` (helper nội bộ của package `tcp`, mật khẩu mặc định `"pass123"`, bind `127.0.0.1:<ephemeral>`).
     - Hai client nối cùng phòng: `c1, banner, ipaddr, err := ConnectToTCPServer(address, "pass123", "sqa-room-1")` và `c2` tương tự.
     - `c2` gọi `message.Send(c2, key, want)`; `c1` lặp `c1.Receive()` **bỏ qua khung keepalive `[]byte{1}`**, rồi gọi `message.Decode(key, raw)`.
  4. `TC-INT-CR-01` (L6, **Chính** — `src/croc/croc_sqa_test.go`):
     - Khởi chạy cụm relay 4 cổng: `relay := startTestRelay(t, 4)` (helper nội bộ của package `croc`).
     - Tạo tệp nhị phân ngẫu nhiên `128*1024 + 37` bytes trong `t.TempDir()`, đổi thư mục nhận bằng `t.Chdir(dstDir)`.
     - Khởi tạo `sender, _ := newTestClient(Options{IsSender: true, SharedSecret: "alpha-bravo-charlie", RelayAddress: relay.address, RelayPorts: relay.allPorts, RelayPassword: "pass123", Curve: "p384", NoPrompt: true, DisableLocal: true, Overwrite: true, Transport: TransportRelay})` và `receiver` tương ứng (`IsSender: false`).
     - Chạy song song 2 goroutine: bên gửi gọi `GetFilesInfo([]string{srcFile}, false, false, nil)` → `sender.Send(filesInfo, emptyFolders, totalFolders)`; bên nhận delay ~80ms rồi gọi `receiver.Receive()`.
     - **Oracle:** So sánh `bytes.Equal(got, payload)`.
  5. `TC-SYS-01` (L7–L8 CLI, **Chính** — `main_sqa_test.go`):
     - Khởi chạy relay bằng binary `./croc`:
       ```bash
       ./croc --pass sqa-system-pass relay --host 127.0.0.1 --ports p1,p2,p3,p4
       ```
     - Chạy bên gửi (env `CROC_SECRET=sqa-file-transfer`, `CROC_CONFIG_DIR=<tmp>`):
       ```bash
       ./croc --relay 127.0.0.1:p1 --pass sqa-system-pass --yes --ignore-stdin --disable-clipboard \
         send --no-local --transport relay <srcPath>
       ```
     - Chạy bên nhận sau 250ms (cùng `CROC_SECRET` trong env):
       ```bash
       ./croc --relay 127.0.0.1:p1 --pass sqa-system-pass --yes --overwrite --out <outDir> \
         --ignore-stdin --disable-clipboard
       ```
     - **Oracle:** Cả 2 tiến trình thoát mã 0, `sha256.Sum256(got) == wantHash`.

### US-2: Truyền tiếp tệp tin bị gián đoạn (Resume)
- **Cơ chế trong `croc`:** `croc` cấp phát trước tệp đích đủ kích thước (`Truncate(size)`), ghi song song từng chunk `models.TCP_BUFFER_SIZE/2` (= `32768` bytes = 32 KiB). Khi chạy lại, `utils.MissingChunksFile(file, size, 32768)` quét các chunk toàn byte `0` và trả về `CurrentFileChunkRanges` dạng `[chunkSize, startOffset, chunkCount]`.
- **Pipeline hàm:** `croc.updateIfRecipientHasFileInfo()` → `utils.MissingChunksFile(existing, size, 32768)` → `croc.askReceiveOverwrite(ctx, root, fileInfo, resumable)` → `croc.Send` / `Receive`.
- **Chi tiết từng ca & cách gọi:**
  1. `TC-INT-CR-06` (L6, **Chính** — `src/croc/croc_sqa_test.go`):
     - Tạo nguồn `totalSize = 256*1024` (8 chunk × 32 KiB) với byte `byte((i%251)+1)` (**khác 0 hoàn toàn** để `MissingChunksFile` phân biệt chính xác chunk đã có vs. chưa có).
     - Ghi sẵn tệp đích `checkpoint.bin` 256 KiB trong `dstDir`: 128 KiB đầu copy từ nguồn, 128 KiB sau giữ nguyên `0x00`.
     - Chạy `sender.Send` + `receiver.Receive` với `Overwrite: true`, `Curve: "p384"`, secret `"kilo-lima-mike"`.
     - **Oracle:** Tệp đích khớp nguồn byte-by-byte **VÀ** kiểm chứng `receiver.CurrentFileChunkRanges == []int64{32768, 131072, 4}` (chỉ kéo 4 chunk cuối từ byte 131072).
  2. `TC-INT-CR-07` (L6, **Phụ** — `src/croc/croc_sqa_test.go`):
     - Tạo tệp dở 128 KiB (50% đầu = `0x5A`, 50% sau = `0x00`).
     - Stub biến package `receiveOverwriteInput = func(context.Context, string) (string, error) { return "n", nil }` (nhớ khôi phục qua `t.Cleanup`).
     - Khởi tạo client bằng `overwriteTestClient(t, FileInfo{Name: "checkpoint.bin", FolderRemote: ".", Size: totalSize}, Options{HashAlgorithm: defaultHashAlgorithm, NoPrompt: true, Overwrite: false})`.
     - Gọi `client.updateIfRecipientHasFileInfo()`.
     - **Oracle:** Không lỗi và tệp `checkpoint.bin` giữ nguyên 100% nội dung dở ban đầu.
  3. `TC-SYS-07` (L7–L8 CLI, **Chính** — `main_sqa_test.go`):
     - Đặt sẵn `backup.bin` 256 KiB (50% đầu khác 0, 50% sau = 0) trong `outDir`, chạy `./croc send` và `./croc --yes --overwrite --out <outDir>` với `CROC_SECRET=sqa-resume-transfer`.
     - **Oracle:** SHA-256 tệp sau resume khớp tệp nguồn.

### US-3: Gửi và nhận thư mục nhiều cấp
- **Pipeline hàm:** `croc.GetFilesInfo(paths, zipFolder, gitIgnore, excludes)` → `receivefs.ValidateEntries` / `Normalize` → `message.Send` / `Decode` → `croc.Send` / `Receive` → `cli.Run` (`--out`).
- **Chi tiết từng ca & cách gọi:**
  1. `TC-INT-CR-02` (L6, **Chính + Phụ** — `src/croc/croc_sqa_test.go`):
     - Tạo cây `project_bundle/` gồm `empty.txt` (0 B), `nested/notes.txt`, `nested/empty_dir/` (thư mục rỗng).
     - Gọi `GetFilesInfo([]string{projectDir}, false, false, nil)` → `sender.Send` & `receiver.Receive` (secret `"delta-echo-foxtrot"`).
     - **Oracle:** `empty.txt` có `Size() == 0`, `nested/notes.txt` khớp nội dung, `nested/empty_dir` tồn tại và `IsDir() == true`.
  2. `TC-SYS-02` (L7–L8 CLI, **Chính** — `main_sqa_test.go`):
     - Gửi cây `release_pkg/{a.txt, sub/b.txt}` bằng `./croc send`, nhận bằng `--out <outDir>` với `CROC_SECRET=sqa-folder-transfer`.

### US-4: Gửi văn bản nhanh và kiểm soát ghi đè tệp
- **Pipeline hàm:** `cli.RunContext(ctx)` → `croc.processSenderInfo(info)` → `croc.Send` / `Receive` → `stdout` / ghi tệp đích.
- **Chi tiết từng ca & cách gọi:**
  1. `TC-SYS-03` (CLI, **Chính** — `main_sqa_test.go`):
     - Gửi bằng `send --no-local --transport relay --text "Hello from croc SQA system test!"` (nhớ đặt `sendCmd.Dir = t.TempDir()` và `recvCmd.Dir = t.TempDir()` để tránh tạo tệp tạm `croc-stdin-*` tại thư mục gốc repo).
     - **Oracle:** `stdout` của lệnh nhận chứa chuỗi đã gửi.
  2. `TC-SYS-04` (CLI, **Phụ** — `main_sqa_test.go`):
     - Ghi sẵn `config.txt` = `"old-version-v1"` trong `outDir`, gửi `config.txt` = `"new-version-v2"`, chạy lệnh nhận kèm `--overwrite --out <outDir>`.
     - **Oracle:** Tệp đích chuyển thành `"new-version-v2"`.
  3. `TC-SYS-06` (CLI, **Phụ** — `main_sqa_test.go`):
     - Chạy `./croc --version`; **Oracle:** mã thoát 0, output chứa `"croc version"`.

### US-5: Xử lý ngoại lệ và bảo mật phiên truyền
- **Tất cả 7 ca đều mang tiêu chí `Phụ (Ngoại lệ)`:**
  1. `TC-INT-MSG-03` (L4 — `src/message/message_sqa_test.go`): Gọi `encodeWithLimit(nil, msg, limit)` vs `limit-1` (`ErrMessageTooLarge`), `DecodeWithLimit` (`compress.ErrDecompressedSizeExceeded`), `Encode`/`Decode` bản tin `TypeBundleOffer` vượt `bundle.MaxControlBytes` (16 KiB), JSON >16 KiB bị hỏng, và `Send` với khóa AES sai độ dài.
  2. `TC-INT-TCP-02` (L5 — `src/tcp/tcp_sqa_test.go`): `ConnectToTCPServer(address, "wrong-password", "sqa-room-auth")` phải trả lỗi.
  3. `TC-INT-TCP-03` (L5 — `src/tcp/tcp_sqa_test.go`): Kiểm tra biên số học `WithMaxRoomsOpen(0)` và `(-1)` trả lỗi; chạy `startConfiguredTestServer(t, WithMaxRoomsOpen(1))`, kết nối `room-slot-1` rồi `room-slot-2`, xác nhận `room-slot-1` bị đẩy (lặp `first.Receive()` bỏ qua keepalive `[]byte{1}` đến khi nhận lỗi EOF) và `len(s.rooms.rooms) == 1`.
  4. `TC-INT-CR-03` (L6 — `src/croc/croc_sqa_test.go`): `croc.New(Options{IsSender: true, SharedSecret: "12345"})` phải trả lỗi.
  5. `TC-INT-CR-04` (L6 — `src/croc/croc_sqa_test.go`): Tạo `ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)`, khởi tạo `NewCtx(ctx, Options{..., Curve: "p384"})`, gọi `receiver.Receive()` phải trả lỗi khi hết 250ms mà không treo.
  6. `TC-INT-CR-05` (L6 — `src/croc/croc_sqa_test.go`): Tạo `&Client{Options: Options{NoPrompt: true, Overwrite: true}}`, gọi `client.processSenderInfo(SenderInfo{FilesToTransfer: []FileInfo{{Name: "pwned.txt", FolderRemote: "../../outside", Size: 10}}})` phải trả `done == true, err != nil`.
  7. `TC-SYS-05` (CLI — `main_sqa_test.go`): 4 ngoại lệ CLI trong 1 test: (A) gửi tệp không tồn tại → exit ≠ 0; (B) `CROC_SECRET=12345` → exit ≠ 0; (C) truyền mã trực tiếp qua `argv` trên UNIX (`./croc ... alpha-bravo-charlie` không có `CROC_SECRET`) → output chứa hướng dẫn `"CROC_SECRET"`; (D) sai mật khẩu relay → exit ≠ 0.

---

## 5. Các Pitfalls thực tế trong `croc v11` (Tránh lặp lỗi cũ)

1. **Chính sách UNIX `CROC_SECRET`:** `croc v11` từ chối `--code` và đối số mã nhận trực tiếp trên dòng lệnh UNIX (tránh lộ mã trong `ps`) trừ khi bật `--classic`. Mọi lệnh CLI E2E phải truyền mã qua biến môi trường `CROC_SECRET`.
2. **Bắt buộc chỉ định `Options.Curve` trong test Go:** Khi gọi `croc.New` / `newTestClient` / `NewCtx` trực tiếp trong Go, bỏ trống `Curve` sẽ gây lỗi `"no such curve"`. Luôn đặt `Curve: "p384"` (hoặc `"siec"`).
3. **Keepalive byte `[]byte{1}` ở `tcp` Relay:** Khi kiểm tra đóng kết nối/eviction trên `comm.Comm`, relay có thể gửi `[]byte{1}` trước khi đóng socket. Phải lọc `bytes.Equal(payload, []byte{1})` trước khi assert EOF hoặc decode `message`.
4. **File rác `croc-stdin-*` khi chạy `--text`:** Luôn set `cmd.Dir = t.TempDir()` cho các tiến trình `./croc send --text` để không để lại tệp tạm ở thư mục gốc repository.
5. **Bind cổng localhost khi chạy test trong sandbox:** Các test `src/tcp`, `src/croc`, `main_sqa_test.go` bind cổng TCP thật trên `127.0.0.1` nên cần quyền chạy ngoài sandbox (không chặn bind localhost).
6. **Chạy script vẽ hình `matplotlib`:** `python3` mặc định không cài `matplotlib`; chạy qua `/Users/huyle/.local/bin/uv run --with matplotlib python3 scripts/...`.

---

## 6. Lệnh tái lập nhanh

```bash
# 1. Phân tích phụ thuộc module (xuất depgraph.json và depgraph.dot)
python3 scripts/sqa_depgraph.py --dot report/artifacts/depgraph.dot --json-out report/artifacts/depgraph.json

# 2. Chạy toàn bộ 94 test SQA và đo C1/C2 tự động (lưu experiment_results.json)
python3 scripts/sqa_run_experiments.py

# 3. Vẽ lại toàn bộ hình (Hình 1 depgraph, 4 hình CFG, 5 hình Pipeline US)
/Users/huyle/.local/bin/uv run --with matplotlib python3 scripts/sqa_plot_depgraph.py
/Users/huyle/.local/bin/uv run --with matplotlib python3 scripts/sqa_plot_cfg.py
/Users/huyle/.local/bin/uv run --with matplotlib python3 scripts/sqa_plot_pipelines.py

# 4. Đồng bộ gói Overleaf/TexPage (không compile PDF)
cp report/main.tex overleaf/report/main.tex
cp report/blackbox_tables.tex overleaf/report/blackbox_tables.tex
cp report/figures/*.pdf overleaf/report/figures/
rm -f overleaf/croc_sqa_report_overleaf.zip
(cd overleaf/report && zip -rq ../croc_sqa_report_overleaf.zip main.tex blackbox_tables.tex figures/)
```

---

## 7. Việc còn có thể làm tiếp (Next Steps cho đồng nghiệp / agent tiếp nhận)

- [ ] **Đồng bộ lại bộ slide (`report/slides.tex` và `overleaf/slides/`):** Hiện tại `report/main.tex` đã mới hơn `report/slides.tex`. Nếu cần thuyết trình khớp 100% với báo cáo bản cuối, cần cập nhật `slides.tex` để:
  - Đổi bảng BVA `codephrase` dùng cột `Tên hàm (inputs)` giống báo cáo.
  - Thêm cột `Tiêu chí` (Chính/Phụ) & `Kết quả` (`Pass`) nếu đưa bảng chi tiết vào slide.
  - Tùy chọn chèn 1–2 hình pipeline tiêu biểu (đặc biệt `figures/pipeline_us2.pdf` cho Resume và `figures/pipeline_us5.pdf` cho Ngoại lệ/Bảo mật) và đồng bộ lại `overleaf/croc_sqa_slides_overleaf.zip`.
- [ ] **Mở rộng CFG chuẩn giáo trình (tùy chọn):** Hiện đã có CFG chuẩn giáo trình (có code & không code) cho 2 hàm phức tạp nhất (`codephrase.Parse` và `receivefs.Normalize`). Nếu giảng viên yêu cầu đủ CFG cho cả 5 hàm lõi, bổ sung thêm vào `scripts/sqa_plot_cfg.py` cho `crypt.DecryptAEAD`, `pakekey.Derive`, và `compress.DecompressTo` (+ `decompress`).
- [ ] **Hoàn thiện thông tin hành chính trên TexPage:** Điền họ tên thành viên, mã sinh viên, tên giảng viên hướng dẫn, mẫu trang bìa UET vào `report/main.tex` và `report/slides.tex` trực tiếp trên TexPage.
- [ ] **Dọn dẹp trước khi nộp git/repo (nếu nộp kèm mã nguồn):** Lưu ý thư mục `anti-ai-slop-writing/` và tệp `overleaf.zip` ở root đang untracked; kiểm tra xem có cần giữ hay tách riêng trước khi commit/nộp bài.
