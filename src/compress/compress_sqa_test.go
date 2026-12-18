package compress

import (
	"bytes"
	"compress/flate"
	"errors"
	"testing"
)

// TestSQA_Compress_RoundTripAndBounds covers Black-box (EP + BVA) and White-box (C2)
// for Compress, CompressTo, CompressWithOption, Decompress, and DecompressTo.
func TestSQA_Compress_RoundTripAndBounds(t *testing.T) {
	t.Run("TC-CM-01_BVA_NegativeMaxOutputSize", func(t *testing.T) {
		compressed := Compress([]byte("abc"))
		if _, err := Decompress(compressed, -1); err == nil {
			t.Fatal("Decompress(maxOutputSize=-1) expected error")
		}
	})

	t.Run("TC-CM-02_BVA_ZeroMaxOutputSize", func(t *testing.T) {
		// Empty input with maxOutputSize=0 -> valid
		emptyCompressed := Compress([]byte{})
		got, err := Decompress(emptyCompressed, 0)
		if err != nil || len(got) != 0 {
			t.Fatalf("Decompress(empty, 0) = (%v, %v), want empty", got, err)
		}
		// 1-byte input with maxOutputSize=0 -> ErrDecompressedSizeExceeded
		oneByteCompressed := Compress([]byte("x"))
		if _, err := Decompress(oneByteCompressed, 0); !errors.Is(err, ErrDecompressedSizeExceeded) {
			t.Fatalf("Decompress(1 byte, 0) err = %v, want ErrDecompressedSizeExceeded", err)
		}
	})

	t.Run("TC-CM-03_BVA_ExactLimitVsMinusOneVsPlusOne", func(t *testing.T) {
		plain := bytes.Repeat([]byte("croc-sqa-"), 128) // 1152 bytes
		compressed := Compress(plain)
		n := int64(len(plain))

		// n - 1 -> exceeds limit
		if _, err := Decompress(compressed, n-1); !errors.Is(err, ErrDecompressedSizeExceeded) {
			t.Fatalf("Decompress(limit=n-1) err = %v, want ErrDecompressedSizeExceeded", err)
		}
		// exact n -> succeeds
		gotExact, err := Decompress(compressed, n)
		if err != nil || !bytes.Equal(gotExact, plain) {
			t.Fatalf("Decompress(limit=n) failed: len=%d err=%v", len(gotExact), err)
		}
		// n + 1 -> succeeds (reusing destination buffer via DecompressTo)
		dst := make([]byte, 0, len(plain)+16)
		gotPlus, err := DecompressTo(dst, compressed, n+1)
		if err != nil || !bytes.Equal(gotPlus, plain) {
			t.Fatalf("DecompressTo(limit=n+1) failed: len=%d err=%v", len(gotPlus), err)
		}
	})

	t.Run("TC-CM-04_C2_CompressToBufferReuseAndGrow", func(t *testing.T) {
		plain := []byte("hello world hello world hello world")
		// cap(dst) < len(src) -> triggers Grow branch
		outSmall := CompressTo(make([]byte, 0, 2), plain)
		// cap(dst) >= len(src) -> skips Grow branch
		outLarge := CompressTo(make([]byte, 0, len(plain)*2), plain)

		pt1, err1 := Decompress(outSmall, 1024)
		pt2, err2 := Decompress(outLarge, 1024)
		if err1 != nil || err2 != nil || !bytes.Equal(pt1, plain) || !bytes.Equal(pt2, plain) {
			t.Fatalf("CompressTo round-trip failed: err1=%v err2=%v", err1, err2)
		}
	})

	t.Run("TC-CM-05_BVA_CompressWithOptionLevelDomain", func(t *testing.T) {
		plain := bytes.Repeat([]byte("abcdef"), 50)
		// Numeric domain of flate compression level is [-2, 9].
		// BVA valid points: min=-2 (HuffmanOnly), min+1=-1 (Default), nom=5, max-1=8, max=9 (BestCompression), plus 0 (NoCompression).
		for _, lvl := range []int{flate.HuffmanOnly, flate.DefaultCompression, flate.NoCompression, 5, 8, flate.BestCompression} {
			c := CompressWithOption(plain, lvl)
			got, err := Decompress(c, int64(len(plain)))
			if err != nil || !bytes.Equal(got, plain) {
				t.Fatalf("CompressWithOption(level=%d) round-trip failed: %v", lvl, err)
			}
		}
		// BVA invalid points just outside [-2, 9]: min-1=-3 and max+1=10.
		for _, invalidLvl := range []int{-3, 10} {
			out := CompressWithOption(plain, invalidLvl)
			if len(out) != 0 {
				t.Fatalf("CompressWithOption(invalid level=%d) len = %d, want 0", invalidLvl, len(out))
			}
		}
	})

	t.Run("TC-CM-06_ECT_CorruptedFlateStream", func(t *testing.T) {
		corrupt := []byte{0xff, 0xff, 0xff, 0xff, 0xff}
		if _, err := Decompress(corrupt, 1024); err == nil {
			t.Fatal("Decompress accepted corrupted flate stream")
		}
		// Truncated stream hitting readErr != io.EOF during probe when maxOutputSize == 0
		if _, err := Decompress(corrupt, 0); err == nil {
			t.Fatal("Decompress(corrupt, 0) expected error")
		}
	})
}
