package pakekey

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

// TestSQA_PakeKey_IdentitiesAndInit covers Black-box (EP) and White-box (C2)
// for Identities and Init.
func TestSQA_PakeKey_IdentitiesAndInit(t *testing.T) {
	t.Run("TC-PK-01_EP_ValidPurposes", func(t *testing.T) {
		for _, purpose := range []string{PurposeTransfer, PurposeLocalProbe, PurposeSSH} {
			idA, idB, err := Identities(purpose, "room-1")
			if err != nil {
				t.Fatalf("Identities(%q) unexpected err: %v", purpose, err)
			}
			if bytes.Equal(idA, idB) {
				t.Fatalf("receiver and sender identities must differ for %q", purpose)
			}
		}
	})

	t.Run("TC-PK-02_EP_InvalidPurposeOrEmptyRoom", func(t *testing.T) {
		if _, _, err := Identities("unknown-purpose", "room-1"); err == nil {
			t.Fatal("expected error for unsupported PAKE purpose")
		}
		if _, _, err := Identities(PurposeTransfer, ""); err == nil {
			t.Fatal("expected error for empty room")
		}
		if _, err := Init([]byte("pass"), 0, DefaultCurve, "bad-purpose", "room-1"); err == nil {
			t.Fatal("Init expected error for invalid purpose")
		}
	})

	t.Run("TC-PK-03_EP_InitAndFullPeerHandshake", func(t *testing.T) {
		receiver, err := Init([]byte("secret-words"), 0, DefaultCurve, PurposeTransfer, "room-alpha")
		if err != nil {
			t.Fatalf("Init receiver err = %v", err)
		}
		sender, err := Init([]byte("secret-words"), 1, DefaultCurve, PurposeTransfer, "room-alpha")
		if err != nil {
			t.Fatalf("Init sender err = %v", err)
		}
		msgA := receiver.Bytes()
		if err := sender.Update(msgA); err != nil {
			t.Fatalf("sender.Update err = %v", err)
		}
		msgB := sender.Bytes()
		if err := receiver.Update(msgB); err != nil {
			t.Fatalf("receiver.Update err = %v", err)
		}
		skA, err := receiver.SessionKey()
		if err != nil {
			t.Fatalf("receiver.SessionKey err = %v", err)
		}
		skB, err := sender.SessionKey()
		if err != nil {
			t.Fatalf("sender.SessionKey err = %v", err)
		}
		if !bytes.Equal(skA, skB) {
			t.Fatal("PAKE session keys did not match")
		}
	})
}

// TestSQA_PakeKey_DeriveAndConfirm covers BVA + C2 for Derive and Confirm.
func TestSQA_PakeKey_DeriveAndConfirm(t *testing.T) {
	validCtx := Context{
		Purpose:   PurposeTransfer,
		Room:      "room-42",
		Curve:     DefaultCurve,
		Initiator: []byte("init-bytes"),
		Responder: []byte("resp-bytes"),
		Salt:      bytes.Repeat([]byte{0xAB}, SaltSize),
	}
	shared := []byte("shared-session-key")

	tests := []struct {
		id        string
		sharedKey []byte
		modify    func(*Context)
		wantErr   bool
	}{
		{
			id:        "TC-PK-04_BVA_EmptySharedKey",
			sharedKey: nil,
			wantErr:   true,
		},
		{
			id:        "TC-PK-05_EP_EmptyCurve",
			sharedKey: shared,
			modify:    func(c *Context) { c.Curve = "" },
			wantErr:   true,
		},
		{
			id:        "TC-PK-06_EP_EmptyInitiator",
			sharedKey: shared,
			modify:    func(c *Context) { c.Initiator = nil },
			wantErr:   true,
		},
		{
			id:        "TC-PK-07_EP_EmptyResponder",
			sharedKey: shared,
			modify:    func(c *Context) { c.Responder = nil },
			wantErr:   true,
		},
		{
			id:        "TC-PK-08_BVA_SaltTooShort_31Bytes",
			sharedKey: shared,
			modify:    func(c *Context) { c.Salt = make([]byte, SaltSize-1) },
			wantErr:   true,
		},
		{
			id:        "TC-PK-09_BVA_SaltTooLong_33Bytes",
			sharedKey: shared,
			modify:    func(c *Context) { c.Salt = make([]byte, SaltSize+1) },
			wantErr:   true,
		},
		{
			id:        "TC-PK-10_EP_InvalidPurposeInDerive",
			sharedKey: shared,
			modify:    func(c *Context) { c.Purpose = "invalid" },
			wantErr:   true,
		},
		{
			id:        "TC-PK-11_BVA_ValidSalt32Bytes",
			sharedKey: shared,
			wantErr:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			ctx := validCtx
			if tc.modify != nil {
				tc.modify(&ctx)
			}
			keys, err := Derive(tc.sharedKey, ctx)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("%s: expected error, got nil", tc.id)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: unexpected err: %v", tc.id, err)
			}
			if len(keys.EncryptionKey) != 32 || len(keys.ConfirmationA) != sha256.Size ||
				len(keys.ConfirmationB) != sha256.Size || len(keys.SASRoot) != 32 || len(keys.SessionID) != 32 {
				t.Fatalf("unexpected derived key lengths: %+v", keys)
			}
			if bytes.Equal(keys.ConfirmationA, keys.ConfirmationB) {
				t.Fatal("ConfirmationA and ConfirmationB must be distinct")
			}
		})
	}

	t.Run("TC-PK-12_BVA_ConfirmConstantTime", func(t *testing.T) {
		keys, err := Derive(shared, validCtx)
		if err != nil {
			t.Fatal(err)
		}
		if !Confirm(keys.ConfirmationA, keys.ConfirmationA) {
			t.Fatal("Confirm failed on matching 32-byte tag")
		}
		if Confirm(keys.ConfirmationA, keys.ConfirmationB) {
			t.Fatal("Confirm accepted mismatched tag")
		}
		// Boundary: length != 32 bytes must be rejected even if equal
		short := make([]byte, sha256.Size-1)
		if Confirm(short, short) {
			t.Fatal("Confirm accepted 31-byte tag")
		}
	})
}
