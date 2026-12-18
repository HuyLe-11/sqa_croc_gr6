package croc

import (
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestSQA_Integration_Croc_CoreTransfers tests Level-6 Bottom-Up integration of
// src/croc with tcp relay, message, pakekey, codephrase, receivefs, compress, and crypt.
func TestSQA_Integration_Croc_CoreTransfers(t *testing.T) {
	t.Run("TC-INT-CR-01_TransferBinaryFileOverRelay", func(t *testing.T) {
		relay := startTestRelay(t, 4)
		srcDir := t.TempDir()
		dstDir := t.TempDir()
		t.Chdir(dstDir)

		payload := make([]byte, 128*1024+37) // 128 KiB + 37 bytes (crosses chunk boundaries)
		if _, err := rand.Read(payload); err != nil {
			t.Fatal(err)
		}
		srcFile := filepath.Join(srcDir, "dataset.bin")
		if err := os.WriteFile(srcFile, payload, 0o644); err != nil {
			t.Fatal(err)
		}

		const secret = "alpha-bravo-charlie"
		sender, err := newTestClient(Options{
			IsSender:      true,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPorts:    append([]string(nil), relay.allPorts...),
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
			Transport:     TransportRelay,
		})
		if err != nil {
			t.Fatalf("sender init err = %v", err)
		}
		receiver, err := newTestClient(Options{
			IsSender:      false,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
		})
		if err != nil {
			t.Fatalf("receiver init err = %v", err)
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			filesInfo, emptyFolders, totalFolders, err := GetFilesInfo([]string{srcFile}, false, false, nil)
			if err != nil {
				t.Errorf("GetFilesInfo err = %v", err)
				return
			}
			if err := sender.Send(filesInfo, emptyFolders, totalFolders); err != nil {
				t.Errorf("sender.Send err = %v", err)
			}
		}()
		time.Sleep(80 * time.Millisecond)
		go func() {
			defer wg.Done()
			if err := receiver.Receive(); err != nil {
				t.Errorf("receiver.Receive err = %v", err)
			}
		}()
		wg.Wait()

		got, err := os.ReadFile(filepath.Join(dstDir, "dataset.bin"))
		if err != nil {
			t.Fatalf("read received file err = %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("received payload mismatch: got %d bytes, want %d bytes", len(got), len(payload))
		}
	})

	t.Run("TC-INT-CR-02_TransferFolderWithEmptyFileAndEmptySubdir", func(t *testing.T) {
		relay := startTestRelay(t, 4)
		srcBase := t.TempDir()
		dstDir := t.TempDir()
		t.Chdir(dstDir)

		projectDir := filepath.Join(srcBase, "project_bundle")
		if err := os.MkdirAll(filepath.Join(projectDir, "nested", "empty_dir"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(projectDir, "empty.txt"), []byte{}, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(projectDir, "nested", "notes.txt"), []byte("sqa nested file"), 0o644); err != nil {
			t.Fatal(err)
		}

		const secret = "delta-echo-foxtrot"
		sender, err := newTestClient(Options{
			IsSender:      true,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPorts:    append([]string(nil), relay.allPorts...),
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
			Transport:     TransportRelay,
		})
		if err != nil {
			t.Fatal(err)
		}
		receiver, err := newTestClient(Options{
			IsSender:      false,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
		})
		if err != nil {
			t.Fatal(err)
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			filesInfo, emptyFolders, totalFolders, err := GetFilesInfo([]string{projectDir}, false, false, nil)
			if err != nil {
				t.Errorf("GetFilesInfo err = %v", err)
				return
			}
			if err := sender.Send(filesInfo, emptyFolders, totalFolders); err != nil {
				t.Errorf("sender.Send err = %v", err)
			}
		}()
		time.Sleep(80 * time.Millisecond)
		go func() {
			defer wg.Done()
			if err := receiver.Receive(); err != nil {
				t.Errorf("receiver.Receive err = %v", err)
			}
		}()
		wg.Wait()

		emptyInfo, err := os.Stat(filepath.Join(dstDir, "project_bundle", "empty.txt"))
		if err != nil || emptyInfo.Size() != 0 {
			t.Fatalf("empty.txt missing or non-zero: info=%v err=%v", emptyInfo, err)
		}
		nestedContent, err := os.ReadFile(filepath.Join(dstDir, "project_bundle", "nested", "notes.txt"))
		if err != nil || string(nestedContent) != "sqa nested file" {
			t.Fatalf("nested/notes.txt = (%q, %v)", nestedContent, err)
		}
		emptyDirInfo, err := os.Stat(filepath.Join(dstDir, "project_bundle", "nested", "empty_dir"))
		if err != nil || !emptyDirInfo.IsDir() {
			t.Fatalf("empty_dir missing or not dir: info=%v err=%v", emptyDirInfo, err)
		}
	})

	t.Run("TC-INT-CR-03_Exception_ShortSecretRejected", func(t *testing.T) {
		_, err := New(Options{
			IsSender:     true,
			SharedSecret: "12345", // < 6 bytes boundary
		})
		if err == nil {
			t.Fatal("croc.New accepted secret shorter than 6 bytes")
		}
	})

	t.Run("TC-INT-CR-04_Exception_ContextCancelUnblocksWaitingReceiver", func(t *testing.T) {
		relay := startTestRelay(t, 2)
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()

		receiver, err := NewCtx(ctx, Options{
			IsSender:      false,
			SharedSecret:  "hotel-india-juliet",
			RelayAddress:  relay.address,
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
		})
		if err != nil {
			t.Fatalf("receiver init err = %v", err)
		}
		if err := receiver.Receive(); err == nil {
			t.Fatal("expected Receive to fail when context times out with no sender")
		}
	})

	t.Run("TC-INT-CR-05_Security_RejectHostilePathTraversalManifest", func(t *testing.T) {
		t.Chdir(t.TempDir())
		client := &Client{Options: Options{NoPrompt: true, Overwrite: true}}
		defer client.closeReceiveFilesystem()

		hostile := SenderInfo{
			FilesToTransfer: []FileInfo{
				{Name: "pwned.txt", FolderRemote: "../../outside", Size: 10},
			},
		}
		done, err := client.processSenderInfo(hostile)
		if !done || err == nil {
			t.Fatalf("processSenderInfo accepted traversal manifest: done=%v err=%v", done, err)
		}
	})

	t.Run("TC-INT-CR-06_ResumeInterruptedPartialFile", func(t *testing.T) {
		relay := startTestRelay(t, 4)
		srcDir := t.TempDir()
		dstDir := t.TempDir()
		t.Chdir(dstDir)

		const totalSize = 256 * 1024 // 8 chunks of 32 KiB
		payload := make([]byte, totalSize)
		for i := range payload {
			// Ensure every chunk has non-zero bytes so MissingChunksFile detects present vs zeroed chunks accurately.
			payload[i] = byte((i%251)+1)
		}
		srcFile := filepath.Join(srcDir, "checkpoint.bin")
		if err := os.WriteFile(srcFile, payload, 0o644); err != nil {
			t.Fatal(err)
		}

		// Simulate an interrupted download at 50%: first 128 KiB written, last 128 KiB still zero-filled.
		partial := make([]byte, totalSize)
		copy(partial[:totalSize/2], payload[:totalSize/2])
		dstFile := filepath.Join(dstDir, "checkpoint.bin")
		if err := os.WriteFile(dstFile, partial, 0o644); err != nil {
			t.Fatal(err)
		}

		const secret = "kilo-lima-mike"
		sender, err := newTestClient(Options{
			IsSender:      true,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPorts:    append([]string(nil), relay.allPorts...),
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
			Transport:     TransportRelay,
		})
		if err != nil {
			t.Fatal(err)
		}
		receiver, err := newTestClient(Options{
			IsSender:      false,
			SharedSecret:  secret,
			RelayAddress:  relay.address,
			RelayPassword: "pass123",
			Curve:         "p384",
			NoPrompt:      true,
			DisableLocal:  true,
			Overwrite:     true,
		})
		if err != nil {
			t.Fatal(err)
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			filesInfo, emptyFolders, totalFolders, err := GetFilesInfo([]string{srcFile}, false, false, nil)
			if err != nil {
				t.Errorf("GetFilesInfo err = %v", err)
				return
			}
			if err := sender.Send(filesInfo, emptyFolders, totalFolders); err != nil {
				t.Errorf("sender.Send err = %v", err)
			}
		}()
		time.Sleep(80 * time.Millisecond)
		go func() {
			defer wg.Done()
			if err := receiver.Receive(); err != nil {
				t.Errorf("receiver.Receive err = %v", err)
			}
		}()
		wg.Wait()

		got, err := os.ReadFile(dstFile)
		if err != nil {
			t.Fatalf("read resumed file err = %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatal("resumed file content does not match source")
		}
		// Verify resume requested only the missing 4 chunks starting at byte 131072: [chunkSize, startOffset, count].
		wantRanges := []int64{32768, totalSize / 2, 4}
		if len(receiver.CurrentFileChunkRanges) != 3 ||
			receiver.CurrentFileChunkRanges[0] != wantRanges[0] ||
			receiver.CurrentFileChunkRanges[1] != wantRanges[1] ||
			receiver.CurrentFileChunkRanges[2] != wantRanges[2] {
			t.Fatalf("expected resume chunk ranges %v, got %v", wantRanges, receiver.CurrentFileChunkRanges)
		}
	})

	t.Run("TC-INT-CR-07_ResumeDeclinedPreservesPartialFile", func(t *testing.T) {
		t.Chdir(t.TempDir())
		const totalSize = 128 * 1024
		partial := make([]byte, totalSize)
		for i := 0; i < totalSize/2; i++ {
			partial[i] = 0x5A
		}
		if err := os.WriteFile("checkpoint.bin", partial, 0o644); err != nil {
			t.Fatal(err)
		}

		origInput := receiveOverwriteInput
		receiveOverwriteInput = func(context.Context, string) (string, error) { return "n", nil }
		t.Cleanup(func() { receiveOverwriteInput = origInput })

		client := overwriteTestClient(t, FileInfo{
			Name:         "checkpoint.bin",
			FolderRemote: ".",
			Size:         totalSize,
		}, Options{
			HashAlgorithm: defaultHashAlgorithm,
			NoPrompt:      true,
			Overwrite:     false,
		})
		if err := client.updateIfRecipientHasFileInfo(); err != nil {
			t.Fatalf("updateIfRecipientHasFileInfo err = %v", err)
		}
		got, err := os.ReadFile("checkpoint.bin")
		if err != nil || !bytes.Equal(got, partial) {
			t.Fatalf("declined resume modified existing partial file (err=%v)", err)
		}
	})
}
