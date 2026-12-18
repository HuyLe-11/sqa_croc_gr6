package codephrase

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
)

type sqaErrReader struct{}

func (sqaErrReader) Read([]byte) (int, error) {
	return 0, errors.New("entropy source failure")
}

// TestSQA_Codephrase_Parse covers Black-box (EP + BVA) and White-box (C2)
// for Parse(secret string).
func TestSQA_Codephrase_Parse(t *testing.T) {
	sha := func(selector string) string {
		sum := sha256.Sum256([]byte(selector + roomHashSuffix))
		return hex.EncodeToString(sum[:])
	}

	tests := []struct {
		id             string
		technique      string
		secret         string
		wantErr        error
		wantFormat     Format
		wantRoom       string
		wantPassphrase string
	}{
		// ECT: string length partition (< 6 bytes invalid, >= 6 bytes valid)
		{
			id:        "TC-CP-01",
			technique: "ECT_empty_string",
			secret:    "",
			wantErr:   ErrCodeTooShort,
		},
		{
			id:        "TC-CP-02",
			technique: "ECT_short_string_5bytes",
			secret:    "12345",
			wantErr:   ErrCodeTooShort,
		},
		{
			id:             "TC-CP-03",
			technique:      "ECT_min_valid_6bytes_legacy",
			secret:         "1234-a",
			wantFormat:     FormatLegacy,
			wantRoom:       sha("1234"),
			wantPassphrase: "a",
		},
		// ECT: word structure / charset partitions
		{
			id:             "TC-CP-04",
			technique:      "ECT_3_EFF_words_with_yoyo",
			secret:         "yo-yo-acid-acorn",
			wantFormat:     FormatThreeWord,
			wantRoom:       sha("yo-yo"),
			wantPassphrase: "acid-acorn",
		},
		{
			id:             "TC-CP-05",
			technique:      "ECT_3_lowercase_ASCII_words",
			secret:         "alpha-bravo-charlie",
			wantFormat:     FormatThreeWord,
			wantRoom:       sha("alpha"),
			wantPassphrase: "bravo-charlie",
		},
		{
			id:             "TC-CP-06",
			technique:      "ECT_4_lowercase_ASCII_words",
			secret:         "alpha-bravo-charlie-delta",
			wantFormat:     FormatFourWord,
			wantRoom:       sha("alpha-bravo"),
			wantPassphrase: "charlie-delta",
		},
		{
			id:             "TC-CP-07",
			technique:      "ECT_legacy_mixed_charset",
			secret:         "9009-Secret-Code",
			wantFormat:     FormatLegacy,
			wantRoom:       sha("9009"),
			wantPassphrase: "Secret-Code",
		},
		{
			id:             "TC-CP-08",
			technique:      "ECT_5_words_legacy_fallback",
			secret:         "one-two-three-four-five",
			wantFormat:     FormatLegacy,
			wantRoom:       sha("one-"),
			wantPassphrase: "wo-three-four-five",
		},
		{
			id:             "TC-CP-09",
			technique:      "ECT_C2_empty_hyphen_segment",
			secret:         "abc--def",
			wantFormat:     FormatLegacy,
			wantRoom:       sha("abc-"),
			wantPassphrase: "def",
		},
	}

	for _, tc := range tests {
		t.Run(tc.id+"_"+tc.technique, func(t *testing.T) {
			got, err := Parse(tc.secret)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) err = %v, want %v", tc.secret, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) unexpected err: %v", tc.secret, err)
			}
			if got.Format != tc.wantFormat || got.RoomName != tc.wantRoom || got.PAKEPassphrase != tc.wantPassphrase {
				t.Fatalf("Parse(%q) = %+v, want format=%q room=%q pass=%q",
					tc.secret, got, tc.wantFormat, tc.wantRoom, tc.wantPassphrase)
			}
		})
	}
}

// TestSQA_Codephrase_RelaySelection covers BVA + C2 for RelayIndex and GenerateForRelay.
func TestSQA_Codephrase_RelaySelection(t *testing.T) {
	t.Run("TC-CP-10_BVA_RelayIndex_InvalidCounts", func(t *testing.T) {
		for _, count := range []int{-1, 0} {
			if _, err := RelayIndex("alpha-bravo-charlie", count); !errors.Is(err, ErrInvalidRelayCount) {
				t.Fatalf("RelayIndex(count=%d) err = %v, want ErrInvalidRelayCount", count, err)
			}
		}
	})

	t.Run("TC-CP-11_BVA_RelayIndex_ValidCounts", func(t *testing.T) {
		idx1, err := RelayIndex("alpha-bravo-charlie", 1)
		if err != nil || idx1 != 0 {
			t.Fatalf("RelayIndex(count=1) = (%d, %v), want (0, nil)", idx1, err)
		}
		idxA, err := RelayIndex("alpha-bravo-charlie", 5)
		idxB, _ := RelayIndex("alpha-bravo-charlie", 5)
		if err != nil || idxA < 0 || idxA >= 5 || idxA != idxB {
			t.Fatalf("RelayIndex(count=5) non-deterministic or out of range: %d, %d, %v", idxA, idxB, err)
		}
	})

	t.Run("TC-CP-12_BVA_GenerateForRelay_Boundaries", func(t *testing.T) {
		// BVA on numeric relayCount (domain [1, +inf): 0=min-1, 1=min, 2=min+1)
		// and numeric relayIndex (domain [0, relayCount-1] with relayCount=4: -1, 0, 1, 2, 3, 4)
		if _, err := GenerateForRelay(0, 0); !errors.Is(err, ErrInvalidRelayCount) {
			t.Fatalf("want ErrInvalidRelayCount for count=0, got %v", err)
		}
		if _, err := GenerateForRelay(0, 1); err != nil {
			t.Fatalf("GenerateForRelay(0, 1) min relayCount err = %v", err)
		}
		if _, err := GenerateForRelay(-1, 4); !errors.Is(err, ErrInvalidRelayIndex) {
			t.Fatalf("want ErrInvalidRelayIndex for index=-1, got %v", err)
		}
		if _, err := GenerateForRelay(4, 4); !errors.Is(err, ErrInvalidRelayIndex) {
			t.Fatalf("want ErrInvalidRelayIndex for index==count, got %v", err)
		}
		// Valid BVA points for relayCount=4: min=0, min+1=1, max-1=2, max=3
		for _, idx := range []int{0, 1, 2, 3} {
			code, err := GenerateForRelay(idx, 4)
			if err != nil {
				t.Fatalf("GenerateForRelay(%d, 4) err = %v", idx, err)
			}
			gotIdx, err := RelayIndex(code, 4)
			if err != nil || gotIdx != idx {
				t.Fatalf("generated code %q mapped to %d, want %d (err=%v)", code, gotIdx, idx, err)
			}
		}
		// Letter code for relay
		letterCode, err := GenerateLettersForRelay(0, 2)
		if err != nil {
			t.Fatalf("GenerateLettersForRelay err = %v", err)
		}
		if parts := strings.Split(letterCode, "-"); len(parts) != 3 || len(parts[0]) != 8 {
			t.Fatalf("unexpected letter code format: %q", letterCode)
		}
	})

	t.Run("TC-CP-13_C2_GeneratorErrorBranches", func(t *testing.T) {
		wantErr := errors.New("boom")
		if _, err := generateForRelay(0, 2, func() (string, error) { return "", wantErr }); !errors.Is(err, wantErr) {
			t.Fatalf("want propagated generator error, got %v", err)
		}
		if _, err := generateWords(sqaErrReader{}, 0); err == nil {
			t.Fatal("expected error for non-positive word count")
		}
		if _, err := generateWords(sqaErrReader{}, 3); err == nil {
			t.Fatal("expected error on entropy reader failure in generateWords")
		}
		if _, err := generateLetters(sqaErrReader{}); err == nil {
			t.Fatal("expected error on entropy reader failure in generateLetters")
		}
		if _, err := generateLetters(io.LimitReader(sqaErrReader{}, 0)); err == nil {
			t.Fatal("expected EOF error in generateLetters")
		}
	})
}

// TestSQA_Codephrase_ParseSSH covers C2 branches for ParseSSH, codeWordSequence, and effWordSequence.
func TestSQA_Codephrase_ParseSSH(t *testing.T) {
	t.Run("TC-CP-14_EP_ValidGeneratedSSH", func(t *testing.T) {
		code, err := GenerateSSH()
		if err != nil {
			t.Fatalf("GenerateSSH() err = %v", err)
		}
		comp, err := ParseSSH(code)
		if err != nil {
			t.Fatalf("ParseSSH(%q) err = %v", code, err)
		}
		if len(comp.RoomName) != 64 || len(strings.Split(comp.PAKEPassphrase, "-")) != 4 {
			t.Fatalf("unexpected SSH components: %+v", comp)
		}
	})

	t.Run("TC-CP-15_C2_EFF_Fallback_WithHyphenatedWord", func(t *testing.T) {
		// 6 EFF words where first is "yo-yo" (7 hyphenated parts)
		secret := "yo-yo-acid-acorn-acre-acts-afar"
		comp, err := ParseSSH(secret)
		if err != nil {
			t.Fatalf("ParseSSH(EFF) err = %v", err)
		}
		if comp.PAKEPassphrase != "acorn-acre-acts-afar" {
			t.Fatalf("unexpected EFF SSH passphrase: %q", comp.PAKEPassphrase)
		}
	})

	t.Run("TC-CP-16_EP_InvalidSSHCodes", func(t *testing.T) {
		invalids := []string{
			"too-short",
			"zzzzzz-yyyyyy-xxxxxx-wwwwww-vvvvvv-uuuuuu", // 6 lowercase words not in either wordlist
			"a-b-c-d-e-f-g-h-i-j-k-l-m",                 // > count*2 parts
		}
		for _, bad := range invalids {
			if _, err := ParseSSH(bad); err == nil {
				t.Fatalf("ParseSSH(%q) expected error, got nil", bad)
			}
		}
		if _, ok := effWordSequence("acid-acorn-acre", 0); ok {
			t.Fatal("effWordSequence with count=0 should return false")
		}
	})
}
