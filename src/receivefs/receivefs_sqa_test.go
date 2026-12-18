package receivefs

import (
	"errors"
	"strings"
	"testing"
)

// TestSQA_ReceiveFS_Normalize covers Black-box (EP + BVA) and White-box (C2)
// for Normalize, ForbiddenComponent, validateComponent, and isWindowsDeviceName.
func TestSQA_ReceiveFS_Normalize(t *testing.T) {
	tests := []struct {
		id        string
		name      string
		allowRoot bool
		want      string
		wantErr   error
	}{
		// Valid normalizations
		{id: "TC-RF-01_EP_SimpleFile", name: "docs/report.pdf", allowRoot: false, want: "docs/report.pdf"},
		{id: "TC-RF-02_EP_BackslashAndDotSegments", name: `dir\.\sub\\file.txt`, allowRoot: false, want: "dir/sub/file.txt"},
		{id: "TC-RF-03_BVA_RootAllowedEmpty", name: "", allowRoot: true, want: "."},
		{id: "TC-RF-04_BVA_RootAllowedDot", name: ".", allowRoot: true, want: "."},
		{id: "TC-RF-05_BVA_RootAllowedDotSlashDot", name: "./.", allowRoot: true, want: "."},
		{id: "TC-RF-06_EP_UnicodeNFDToNFC", name: "cafe\u0301.txt", allowRoot: false, want: "caf\u00e9.txt"},
		{id: "TC-RF-07_EP_GitAllowed", name: ".git/config", allowRoot: false, want: ".git/config"},
		{id: "TC-RF-08_C2_TildeNonAliasAllowed", name: "ssh~", allowRoot: false, want: "ssh~"},
		{id: "TC-RF-09_C2_TildeNonDigitAllowed", name: "ssh~abc", allowRoot: false, want: "ssh~abc"},

		// Unsafe / security rejections
		{id: "TC-RF-10_EP_InvalidUTF8", name: "bad\xffname", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-11_BVA_RootDisallowedEmpty", name: "", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-12_BVA_RootDisallowedDotSlashDot", name: "./.", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-13_EP_AbsolutePOSIX", name: "/etc/passwd", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-14_EP_WindowsDriveVolume", name: "C:/Windows/win.ini", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-15_EP_WindowsUNC", name: `\\server\share\a.txt`, allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-16_EP_ParentTraversal", name: "a/../../etc/passwd", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-17_EP_ControlChar", name: "file\x00name.txt", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-18_EP_WindowsADS", name: "file.txt:stream", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-19_EP_TrailingDot", name: "file.", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-20_EP_TrailingSpace", name: "file ", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-21_EP_WindowsDeviceCON", name: "con.txt", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-22_BVA_WindowsDeviceCOM1", name: "COM1", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-23_BVA_WindowsDeviceLPT9", name: "lpt9.log", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-24_C2_WindowsDeviceSuperscript", name: "COM¹", allowRoot: false, wantErr: ErrUnsafePath},
		{id: "TC-RF-25_BVA_COM0Allowed", name: "COM0", allowRoot: false, want: "COM0"},

		// Sensitive receiver directories
		{id: "TC-RF-26_EP_SensitiveSSH", name: ".ssh/authorized_keys", allowRoot: false, wantErr: ErrSensitivePath},
		{id: "TC-RF-27_EP_SensitiveGNUPG", name: ".GNUPG/trustdb.gpg", allowRoot: false, wantErr: ErrSensitivePath},
		{id: "TC-RF-28_C2_SensitiveNTFS83Alias", name: "SSH~1/authorized_keys", allowRoot: false, wantErr: ErrSensitivePath},
	}

	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			got, err := Normalize(tc.name, tc.allowRoot)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Normalize(%q, %v) err = %v, want %v", tc.name, tc.allowRoot, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Normalize(%q, %v) unexpected err: %v", tc.name, tc.allowRoot, err)
			}
			if got != tc.want {
				t.Fatalf("Normalize(%q, %v) = %q, want %q", tc.name, tc.allowRoot, got, tc.want)
			}
		})
	}
}

// TestSQA_ReceiveFS_NormalizeSymlinkTarget covers BVA + C2 for NormalizeSymlinkTarget.
func TestSQA_ReceiveFS_NormalizeSymlinkTarget(t *testing.T) {
	t.Run("TC-RF-29_BVA_SymlinkDepthBoundaries", func(t *testing.T) {
		// linkDir depth=2 ("a/b"): 2 parent hops reaches root (allowed), 3 hops escapes (rejected)
		got, err := NormalizeSymlinkTarget("a/b", "../../target.txt")
		if err != nil || got != "../../target.txt" {
			t.Fatalf("exact depth symlink = (%q, %v), want ../../target.txt", got, err)
		}
		// Exact depth pointing to root directory itself -> "../.."
		gotRoot, err := NormalizeSymlinkTarget("a/b", "../..")
		if err != nil || gotRoot != "../.." {
			t.Fatalf("exact depth root symlink = (%q, %v), want ../..", gotRoot, err)
		}
		// Exceeding depth by 1 -> escapes receive directory
		if _, err := NormalizeSymlinkTarget("a/b", "../../../escape.txt"); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("escaping symlink err = %v, want ErrUnsafePath", err)
		}
	})

	t.Run("TC-RF-30_BVA_SymlinkLengthAndValidity", func(t *testing.T) {
		// Empty target
		if _, err := NormalizeSymlinkTarget(".", ""); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("empty target err = %v", err)
		}
		// Target exceeding MaxSymlinkTargetBytes (64 KiB + 1)
		oversized := strings.Repeat("a", MaxSymlinkTargetBytes+1)
		if _, err := NormalizeSymlinkTarget(".", oversized); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("oversized target err = %v", err)
		}
		// Target at exact boundary (64 KiB)
		atMax := strings.Repeat("a", MaxSymlinkTargetBytes)
		if got, err := NormalizeSymlinkTarget(".", atMax); err != nil || len(got) != MaxSymlinkTargetBytes {
			t.Fatalf("exact max target failed: len=%d err=%v", len(got), err)
		}
		// Control character in target
		if _, err := NormalizeSymlinkTarget(".", "bad\ntarget"); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("control char target err = %v", err)
		}
		// Invalid linkDir
		if _, err := NormalizeSymlinkTarget("../outside", "file.txt"); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("invalid linkDir err = %v", err)
		}
		// Absolute symlink target -> wraps ErrAbsoluteSymlinkTarget
		if _, err := NormalizeSymlinkTarget("sub", "/etc/hosts"); !errors.Is(err, ErrAbsoluteSymlinkTarget) {
			t.Fatalf("absolute symlink err = %v, want ErrAbsoluteSymlinkTarget", err)
		}
		// ".." after a regular component -> rejected by Normalize(rest, true)
		if _, err := NormalizeSymlinkTarget("a/b", "sub/../file.txt"); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("mid-path traversal symlink err = %v", err)
		}
	})
}

// TestSQA_ReceiveFS_ValidateEntries covers EP + C2 for manifest collision detection.
func TestSQA_ReceiveFS_ValidateEntries(t *testing.T) {
	t.Run("TC-RF-31_EP_ValidManifest", func(t *testing.T) {
		entries := []Entry{
			{Path: "docs", Kind: KindDirectory},
			{Path: "docs/readme.md", Kind: KindFile},
			{Path: "docs/link", Kind: KindSymlink},
		}
		got, err := ValidateEntries(entries)
		if err != nil || len(got) != 3 {
			t.Fatalf("ValidateEntries valid err = %v, len = %d", err, len(got))
		}
	})

	t.Run("TC-RF-32_EP_CaseFoldAndUnicodeCollision", func(t *testing.T) {
		_, err := ValidateEntries([]Entry{
			{Path: "Report.txt", Kind: KindFile},
			{Path: "report.txt", Kind: KindFile},
		})
		if !errors.Is(err, ErrPathCollision) {
			t.Fatalf("case-fold collision err = %v, want ErrPathCollision", err)
		}

		_, err = ValidateEntries([]Entry{
			{Path: "caf\u00e9.txt", Kind: KindFile},
			{Path: "cafe\u0301.txt", Kind: KindFile},
		})
		if !errors.Is(err, ErrPathCollision) {
			t.Fatalf("unicode NFC/NFD collision err = %v, want ErrPathCollision", err)
		}
	})

	t.Run("TC-RF-33_C2_FileBeneathNonDirectoryAndInvalidEntry", func(t *testing.T) {
		_, err := ValidateEntries([]Entry{
			{Path: "node", Kind: KindFile},
			{Path: "node/child.txt", Kind: KindFile},
		})
		if !errors.Is(err, ErrPathCollision) {
			t.Fatalf("ancestor file collision err = %v, want ErrPathCollision", err)
		}

		_, err = ValidateEntries([]Entry{
			{Path: "../evil", Kind: KindFile},
		})
		if !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("invalid entry err = %v, want ErrUnsafePath", err)
		}
	})
}
