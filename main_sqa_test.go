package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func sqaReservePorts(t *testing.T, count int) []string {
	t.Helper()
	listeners := make([]net.Listener, 0, count)
	ports := make([]string, 0, count)
	for range count {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			for _, l := range listeners {
				_ = l.Close()
			}
			t.Fatalf("reserve port: %v", err)
		}
		listeners = append(listeners, ln)
		_, p, _ := net.SplitHostPort(ln.Addr().String())
		ports = append(ports, p)
	}
	for _, ln := range listeners {
		_ = ln.Close()
	}
	return ports
}

func sqaCrocBinary(t *testing.T) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(cwd, "croc")
	if info, err := os.Stat(existing); err == nil && !info.IsDir() {
		return existing
	}
	bin := filepath.Join(t.TempDir(), "croc-sqa-bin")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build croc binary: %v\n%s", err, out)
	}
	return bin
}

func sqaStartCLIRelay(t *testing.T, bin, password string) (string, func()) {
	t.Helper()
	ports := sqaReservePorts(t, 4)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin,
		"--pass", password,
		"relay",
		"--host", "127.0.0.1",
		"--ports", strings.Join(ports, ","),
	)
	var logBuf bytes.Buffer
	cmd.Stdout = &logBuf
	cmd.Stderr = &logBuf
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start croc relay: %v", err)
	}

	addr := net.JoinHostPort("127.0.0.1", ports[0])
	deadline := time.Now().Add(5 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			ready = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		cancel()
		_ = cmd.Wait()
		t.Fatalf("croc relay did not listen on %s; output:\n%s", addr, logBuf.String())
	}

	stop := func() {
		cancel()
		_ = cmd.Wait()
	}
	return addr, stop
}

func sqaBaseEnv(t *testing.T, secret string) []string {
	t.Helper()
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "CROC_SECRET=") || strings.HasPrefix(kv, "CROC_CONFIG_DIR=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "CROC_CONFIG_DIR="+t.TempDir())
	if secret != "" {
		env = append(env, "CROC_SECRET="+secret)
	}
	return env
}

// TestSQA_System_CLI_EndToEnd verifies User Stories end-to-end against the
// compiled croc CLI executable (Level 7/8 System Testing).
func TestSQA_System_CLI_EndToEnd(t *testing.T) {
	bin := sqaCrocBinary(t)
	const relayPass = "sqa-system-pass"
	relayAddr, stopRelay := sqaStartCLIRelay(t, bin, relayPass)
	defer stopRelay()

	t.Run("TC-SYS-01_US1_US3_SendAndReceiveBinaryFile", func(t *testing.T) {
		srcDir := t.TempDir()
		outDir := t.TempDir()
		content := bytes.Repeat([]byte("SQA-END-TO-END-FILE-DATA-0123456789\n"), 2000)
		srcPath := filepath.Join(srcDir, "deliverable.dat")
		if err := os.WriteFile(srcPath, content, 0o644); err != nil {
			t.Fatal(err)
		}
		wantHash := sha256.Sum256(content)

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		const code = "sqa-file-transfer"

		sendCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", "--transport", "relay", srcPath,
		)
		sendCmd.Env = sqaBaseEnv(t, code)
		var sendOut bytes.Buffer
		sendCmd.Stdout = &sendOut
		sendCmd.Stderr = &sendOut
		if err := sendCmd.Start(); err != nil {
			t.Fatalf("start send: %v", err)
		}

		time.Sleep(250 * time.Millisecond)
		recvCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--overwrite", "--out", outDir,
			"--ignore-stdin", "--disable-clipboard",
		)
		recvCmd.Env = sqaBaseEnv(t, code)
		recvOut, recvErr := recvCmd.CombinedOutput()
		sendErr := sendCmd.Wait()
		if recvErr != nil || sendErr != nil {
			t.Fatalf("E2E file transfer failed: sendErr=%v recvErr=%v\nsend:\n%s\nrecv:\n%s",
				sendErr, recvErr, sendOut.String(), string(recvOut))
		}

		got, err := os.ReadFile(filepath.Join(outDir, "deliverable.dat"))
		if err != nil {
			t.Fatalf("read received file: %v", err)
		}
		if gotHash := sha256.Sum256(got); gotHash != wantHash {
			t.Fatalf("SHA-256 mismatch: got %x, want %x", gotHash, wantHash)
		}
	})

	t.Run("TC-SYS-02_US3_SendAndReceiveFolderTree", func(t *testing.T) {
		srcDir := t.TempDir()
		outDir := t.TempDir()
		folder := filepath.Join(srcDir, "release_pkg")
		if err := os.MkdirAll(filepath.Join(folder, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "a.txt"), []byte("alpha"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "sub", "b.txt"), []byte("beta"), 0o644); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		const code = "sqa-folder-transfer"

		sendCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", "--transport", "relay", folder,
		)
		sendCmd.Env = sqaBaseEnv(t, code)
		var sendOut bytes.Buffer
		sendCmd.Stdout = &sendOut
		sendCmd.Stderr = &sendOut
		if err := sendCmd.Start(); err != nil {
			t.Fatal(err)
		}

		time.Sleep(250 * time.Millisecond)
		recvCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--overwrite", "--out", outDir,
			"--ignore-stdin", "--disable-clipboard",
		)
		recvCmd.Env = sqaBaseEnv(t, code)
		recvOut, recvErr := recvCmd.CombinedOutput()
		sendErr := sendCmd.Wait()
		if recvErr != nil || sendErr != nil {
			t.Fatalf("E2E folder transfer failed: sendErr=%v recvErr=%v\nsend:\n%s\nrecv:\n%s",
				sendErr, recvErr, sendOut.String(), string(recvOut))
		}

		gotA, err := os.ReadFile(filepath.Join(outDir, "release_pkg", "a.txt"))
		if err != nil || string(gotA) != "alpha" {
			t.Fatalf("a.txt = (%q, %v)", gotA, err)
		}
		gotB, err := os.ReadFile(filepath.Join(outDir, "release_pkg", "sub", "b.txt"))
		if err != nil || string(gotB) != "beta" {
			t.Fatalf("sub/b.txt = (%q, %v)", gotB, err)
		}
	})

	t.Run("TC-SYS-03_US4_SendAndReceiveTextMessage", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		const code = "sqa-text-message"
		const secretText = "Hello from croc SQA system test!"

		sendCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", "--transport", "relay", "--text", secretText,
		)
		sendCmd.Dir = t.TempDir()
		sendCmd.Env = sqaBaseEnv(t, code)
		var sendOut bytes.Buffer
		sendCmd.Stdout = &sendOut
		sendCmd.Stderr = &sendOut
		if err := sendCmd.Start(); err != nil {
			t.Fatal(err)
		}

		time.Sleep(250 * time.Millisecond)
		recvCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
		)
		recvCmd.Dir = t.TempDir()
		recvCmd.Env = sqaBaseEnv(t, code)
		var stdout, stderr bytes.Buffer
		recvCmd.Stdout = &stdout
		recvCmd.Stderr = &stderr
		recvErr := recvCmd.Run()
		sendErr := sendCmd.Wait()
		if recvErr != nil || sendErr != nil {
			t.Fatalf("E2E text transfer failed: sendErr=%v recvErr=%v\nsend:\n%s\nrecv stdout:\n%s\nrecv stderr:\n%s",
				sendErr, recvErr, sendOut.String(), stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), secretText) {
			t.Fatalf("received text stdout = %q, want substring %q", stdout.String(), secretText)
		}
	})

	t.Run("TC-SYS-04_US4_OverwriteExistingFileFlag", func(t *testing.T) {
		srcDir := t.TempDir()
		outDir := t.TempDir()
		srcFile := filepath.Join(srcDir, "config.txt")
		dstFile := filepath.Join(outDir, "config.txt")
		if err := os.WriteFile(srcFile, []byte("new-version-v2"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dstFile, []byte("old-version-v1"), 0o644); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		const code = "sqa-overwrite-case"

		sendCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", "--transport", "relay", srcFile,
		)
		sendCmd.Env = sqaBaseEnv(t, code)
		if err := sendCmd.Start(); err != nil {
			t.Fatal(err)
		}

		time.Sleep(250 * time.Millisecond)
		recvCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--overwrite", "--out", outDir,
			"--ignore-stdin", "--disable-clipboard",
		)
		recvCmd.Env = sqaBaseEnv(t, code)
		out, recvErr := recvCmd.CombinedOutput()
		sendErr := sendCmd.Wait()
		if recvErr != nil || sendErr != nil {
			t.Fatalf("overwrite transfer failed: sendErr=%v recvErr=%v\n%s", sendErr, recvErr, string(out))
		}
		got, err := os.ReadFile(dstFile)
		if err != nil || string(got) != "new-version-v2" {
			t.Fatalf("overwritten file = (%q, %v), want new-version-v2", got, err)
		}
	})

	t.Run("TC-SYS-05_US4_CLIExceptionsAndUnixSecretPolicy", func(t *testing.T) {
		// Exception A: send non-existent file
		cmdMissing := exec.Command(bin,
			"--relay", relayAddr, "--pass", relayPass, "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", filepath.Join(t.TempDir(), "does-not-exist.txt"),
		)
		cmdMissing.Env = sqaBaseEnv(t, "sqa-missing-file")
		if out, err := cmdMissing.CombinedOutput(); err == nil {
			t.Fatalf("expected non-zero exit for missing file, output:\n%s", string(out))
		}

		// Exception B: send with CROC_SECRET shorter than 6 characters
		tmpFile := filepath.Join(t.TempDir(), "ok.txt")
		_ = os.WriteFile(tmpFile, []byte("ok"), 0o644)
		cmdShort := exec.Command(bin,
			"--relay", relayAddr, "--pass", relayPass, "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", tmpFile,
		)
		cmdShort.Env = sqaBaseEnv(t, "12345")
		if out, err := cmdShort.CombinedOutput(); err == nil {
			t.Fatalf("expected non-zero exit for short CROC_SECRET (<6 chars), output:\n%s", string(out))
		}

		// Exception C: UNIX security policy blocks receive code on argv unless --classic
		cmdArgvCode := exec.Command(bin,
			"--relay", relayAddr, "--pass", relayPass, "--ignore-stdin", "--disable-clipboard",
			"alpha-bravo-charlie",
		)
		cmdArgvCode.Env = sqaBaseEnv(t, "")
		outArgv, _ := cmdArgvCode.CombinedOutput()
		if !strings.Contains(string(outArgv), "CROC_SECRET") {
			t.Fatalf("expected UNIX CROC_SECRET security guidance, got:\n%s", string(outArgv))
		}

		// Exception D: wrong relay password fails fast
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmdWrongPass := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", "wrong-relay-pass-"+strconv.Itoa(1),
			"--yes", "--ignore-stdin", "--disable-clipboard",
		)
		cmdWrongPass.Env = sqaBaseEnv(t, "sqa-wrong-pass-code")
		if out, err := cmdWrongPass.CombinedOutput(); err == nil {
			t.Fatalf("expected failure with wrong relay password, output:\n%s", string(out))
		}
	})

	t.Run("TC-SYS-06_US4_VersionFlagCheck", func(t *testing.T) {
		out, err := exec.Command(bin, "--version").CombinedOutput()
		if err != nil || !strings.Contains(strings.ToLower(string(out)), "croc version") {
			t.Fatalf("--version output = %q, err = %v", string(out), err)
		}
		_ = fmt.Sprintf("verified binary %s", bin)
	})

	t.Run("TC-SYS-07_US2_ResumePartialFileOverCLI", func(t *testing.T) {
		srcDir := t.TempDir()
		outDir := t.TempDir()

		const totalSize = 256 * 1024 // 256 KiB
		fullData := make([]byte, totalSize)
		for i := range fullData {
			fullData[i] = byte((i%241)+1)
		}
		srcPath := filepath.Join(srcDir, "backup.bin")
		if err := os.WriteFile(srcPath, fullData, 0o644); err != nil {
			t.Fatal(err)
		}
		wantHash := sha256.Sum256(fullData)

		// Pre-populate 50% received file (first half intact, second half zero-filled).
		partial := make([]byte, totalSize)
		copy(partial[:totalSize/2], fullData[:totalSize/2])
		dstPath := filepath.Join(outDir, "backup.bin")
		if err := os.WriteFile(dstPath, partial, 0o644); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		const code = "sqa-resume-transfer"

		sendCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--ignore-stdin", "--disable-clipboard",
			"send", "--no-local", "--transport", "relay", srcPath,
		)
		sendCmd.Dir = t.TempDir()
		sendCmd.Env = sqaBaseEnv(t, code)
		var sendOut bytes.Buffer
		sendCmd.Stdout = &sendOut
		sendCmd.Stderr = &sendOut
		if err := sendCmd.Start(); err != nil {
			t.Fatal(err)
		}

		time.Sleep(250 * time.Millisecond)
		recvCmd := exec.CommandContext(ctx, bin,
			"--relay", relayAddr, "--pass", relayPass, "--yes", "--overwrite", "--out", outDir,
			"--ignore-stdin", "--disable-clipboard",
		)
		recvCmd.Dir = t.TempDir()
		recvCmd.Env = sqaBaseEnv(t, code)
		recvOut, recvErr := recvCmd.CombinedOutput()
		sendErr := sendCmd.Wait()
		if recvErr != nil || sendErr != nil {
			t.Fatalf("E2E resume transfer failed: sendErr=%v recvErr=%v\nsend:\n%s\nrecv:\n%s",
				sendErr, recvErr, sendOut.String(), string(recvOut))
		}

		got, err := os.ReadFile(dstPath)
		if err != nil {
			t.Fatalf("read resumed file: %v", err)
		}
		if gotHash := sha256.Sum256(got); gotHash != wantHash {
			t.Fatalf("resumed SHA-256 mismatch: got %x, want %x", gotHash, wantHash)
		}
	})
}
