package crypt

import (
	"bytes"
	"testing"
)

// TestSQA_Crypt_KeyDerivation covers Black-box (EP + BVA) and White-box (C2)
// for New (PBKDF2) and NewArgon2.
func TestSQA_Crypt_KeyDerivation(t *testing.T) {
	t.Run("TC-CR-01_BVA_New_EmptyPassphrase", func(t *testing.T) {
		if _, _, err := New(nil, nil); err == nil {
			t.Fatal("New(nil, nil) expected error for empty passphrase")
		}
		if _, _, err := New([]byte{}, []byte("12345678")); err == nil {
			t.Fatal("New(empty, salt) expected error for empty passphrase")
		}
	})

	t.Run("TC-CR-02_BVA_New_MinPassphrase_NilVsProvidedSalt", func(t *testing.T) {
		// len(passphrase) == 1 (lower valid boundary), nil salt -> auto-generate 8-byte salt
		key1, salt1, err := New([]byte("a"), nil)
		if err != nil {
			t.Fatalf("New min passphrase err = %v", err)
		}
		if len(key1) != 32 || len(salt1) != 8 {
			t.Fatalf("unexpected key/salt lengths: %d/%d", len(key1), len(salt1))
		}
		// Deterministic reproduction with provided salt
		key2, salt2, err := New([]byte("a"), salt1)
		if err != nil {
			t.Fatalf("New with salt err = %v", err)
		}
		if !bytes.Equal(key1, key2) || !bytes.Equal(salt1, salt2) {
			t.Fatal("New with same passphrase and salt must be deterministic")
		}
	})

	t.Run("TC-CR-03_BVA_NewArgon2_EmptyAndValid", func(t *testing.T) {
		if _, _, err := NewArgon2([]byte{}, nil); err == nil {
			t.Fatal("NewArgon2 empty passphrase expected error")
		}
		aead1, salt1, err := NewArgon2([]byte("p"), nil)
		if err != nil || aead1 == nil || len(salt1) != 8 {
			t.Fatalf("NewArgon2(nil salt) = (%v, len=%d, %v)", aead1, len(salt1), err)
		}
		aead2, salt2, err := NewArgon2([]byte("p"), salt1)
		if err != nil || !bytes.Equal(salt1, salt2) {
			t.Fatalf("NewArgon2(explicit salt) err = %v", err)
		}
		// Verify both derived AEADs interoperate
		ct, err := EncryptChaCha([]byte("argon2-check"), aead1)
		if err != nil {
			t.Fatalf("EncryptChaCha err = %v", err)
		}
		pt, err := DecryptChaCha(ct, aead2)
		if err != nil || string(pt) != "argon2-check" {
			t.Fatalf("DecryptChaCha = (%q, %v), want argon2-check", pt, err)
		}
	})
}

// TestSQA_Crypt_AESGCM covers Black-box (EP + BVA) and White-box (C2)
// for NewAESGCM, Encrypt, Decrypt, EncryptAEADTo, DecryptAEAD, DecryptAEADInPlace.
func TestSQA_Crypt_AESGCM(t *testing.T) {
	t.Run("TC-CR-04_BVA_AESKeySizes", func(t *testing.T) {
		invalidLens := []int{0, 15, 17, 23, 25, 31, 33}
		for _, n := range invalidLens {
			key := bytes.Repeat([]byte{0x42}, n)
			if _, err := Encrypt([]byte("hi"), key); err == nil {
				t.Fatalf("Encrypt accepted invalid AES key size %d", n)
			}
			if _, err := Decrypt(bytes.Repeat([]byte{0x01}, 40), key); err == nil {
				t.Fatalf("Decrypt accepted invalid AES key size %d", n)
			}
		}
		for _, n := range []int{16, 24, 32} {
			key := bytes.Repeat([]byte{0x42}, n)
			ct, err := Encrypt([]byte("hello"), key)
			if err != nil {
				t.Fatalf("Encrypt failed for valid AES key size %d: %v", n, err)
			}
			pt, err := Decrypt(ct, key)
			if err != nil || string(pt) != "hello" {
				t.Fatalf("Decrypt failed for AES key size %d: (%q, %v)", n, pt, err)
			}
		}
	})

	t.Run("TC-CR-05_BVA_CiphertextLengthAndTampering", func(t *testing.T) {
		key, _, err := New([]byte("secret-pass"), []byte("12345678"))
		if err != nil {
			t.Fatal(err)
		}
		aead, err := NewAESGCM(key)
		if err != nil {
			t.Fatal(err)
		}
		minValid := aead.NonceSize() + aead.Overhead() // 12 + 16 = 28

		// Boundary: minValid - 1 (27 bytes) -> rejected by both DecryptAEAD and DecryptAEADInPlace
		shortCT := make([]byte, minValid-1)
		if _, err := DecryptAEAD(shortCT, aead); err == nil {
			t.Fatal("DecryptAEAD accepted ciphertext shorter than nonce+overhead")
		}
		if _, err := DecryptAEADInPlace(shortCT, aead); err == nil {
			t.Fatal("DecryptAEADInPlace accepted ciphertext shorter than nonce+overhead")
		}

		// Boundary: empty plaintext -> ciphertext length == exactly minValid (28 bytes)
		emptyCT, err := EncryptAEAD([]byte{}, aead)
		if err != nil || len(emptyCT) != minValid {
			t.Fatalf("EncryptAEAD(empty) len=%d err=%v, want len=%d", len(emptyCT), err, minValid)
		}
		if pt, err := DecryptAEAD(emptyCT, aead); err != nil || len(pt) != 0 {
			t.Fatalf("DecryptAEAD(empty) = (%v, %v), want empty", pt, err)
		}

		// Normal plaintext + EncryptAEADTo with sufficient buffer capacity (reuses dst branch)
		plain := []byte("confidential payload")
		required := aead.NonceSize() + len(plain) + aead.Overhead()
		reusedDst := make([]byte, 0, required)
		ct, err := EncryptAEADTo(reusedDst, plain, aead)
		if err != nil {
			t.Fatalf("EncryptAEADTo(reused) err = %v", err)
		}
		if &ct[0] != &reusedDst[:1][0] {
			t.Fatal("EncryptAEADTo did not reuse destination buffer when capacity was sufficient")
		}

		// DecryptAEADInPlace succeeds on authentic ciphertext
		buf := append([]byte(nil), ct...)
		got, err := DecryptAEADInPlace(buf, aead)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("DecryptAEADInPlace = (%q, %v), want %q", got, err, plain)
		}

		// Tampered ciphertext byte -> authentication failure
		tampered := append([]byte(nil), ct...)
		tampered[len(tampered)-1] ^= 0xFF
		if _, err := Decrypt(tampered, key); err == nil {
			t.Fatal("Decrypt accepted tampered ciphertext")
		}

		// Wrong key -> authentication failure
		wrongKey, _, _ := New([]byte("wrong-pass"), []byte("12345678"))
		if _, err := Decrypt(ct, wrongKey); err == nil {
			t.Fatal("Decrypt accepted ciphertext with wrong key")
		}
	})
}

// TestSQA_Crypt_ChaCha covers BVA + C2 for EncryptChaCha and DecryptChaCha.
func TestSQA_Crypt_ChaCha(t *testing.T) {
	aead, _, err := NewArgon2([]byte("chacha-pass"), []byte("saltsalt"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("TC-CR-06_BVA_ChaChaShortCiphertext", func(t *testing.T) {
		// len < NonceSize (23 < 24) -> "ciphertext too short"
		if _, err := DecryptChaCha(make([]byte, aead.NonceSize()-1), aead); err == nil {
			t.Fatal("DecryptChaCha accepted message shorter than nonce")
		}
		// len == NonceSize (24) -> passes length check, fails AEAD auth
		if _, err := DecryptChaCha(make([]byte, aead.NonceSize()), aead); err == nil {
			t.Fatal("DecryptChaCha accepted nonce-only message")
		}
	})

	t.Run("TC-CR-07_EP_ChaChaRoundTripAndTamper", func(t *testing.T) {
		for _, payload := range [][]byte{{}, []byte("croc-sqa-chacha-payload")} {
			ct, err := EncryptChaCha(payload, aead)
			if err != nil {
				t.Fatalf("EncryptChaCha err = %v", err)
			}
			pt, err := DecryptChaCha(ct, aead)
			if err != nil || !bytes.Equal(pt, payload) {
				t.Fatalf("DecryptChaCha mismatch: got %q err %v", pt, err)
			}
			ct[len(ct)-1] ^= 0x01
			if _, err := DecryptChaCha(ct, aead); err == nil {
				t.Fatal("DecryptChaCha accepted tampered tag")
			}
		}
	})
}
