package message

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/bundle"
	"github.com/schollz/croc/v11/src/comm"
	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/crypt"
)

// TestSQA_Integration_Message_CommCryptCompress tests Level-4 integration of
// message + comm + compress + crypt + bundle over an in-memory net.Pipe.
func TestSQA_Integration_Message_CommCryptCompress(t *testing.T) {
	key, _, err := crypt.New([]byte("integration-secret"), []byte("12345678"))
	if err != nil {
		t.Fatal(err)
	}
	wrongKey, _, err := crypt.New([]byte("wrong-secret"), []byte("12345678"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("TC-INT-MSG-01_UnencryptedSendReceiveOverComm", func(t *testing.T) {
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		want := Message{
			Type:     TypePAKE,
			Version:  2,
			Message:  "hello-relay",
			Bytes:    []byte{0x01, 0x02, 0x03},
			Features: []string{"pake-v2"},
		}
		if want.String() == "" {
			t.Fatal("Message.String() should return non-empty JSON")
		}

		errCh := make(chan error, 1)
		go func() {
			errCh <- Send(comm.New(c1), nil, want)
		}()

		raw, err := comm.New(c2).Receive()
		if err != nil {
			t.Fatalf("comm.Receive err = %v", err)
		}
		if err := <-errCh; err != nil {
			t.Fatalf("message.Send err = %v", err)
		}
		got, err := Decode(nil, raw)
		if err != nil {
			t.Fatalf("message.Decode err = %v", err)
		}
		if got.Type != want.Type || got.Version != want.Version || got.Message != want.Message || !bytes.Equal(got.Bytes, want.Bytes) {
			t.Fatalf("decoded message = %+v, want %+v", got, want)
		}
	})

	t.Run("TC-INT-MSG-02_EncryptedSendReceiveAndWrongKey", func(t *testing.T) {
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		want := Message{
			Type:    TypeFileInfo,
			Message: "report.pdf",
			Num:     42,
		}
		errCh := make(chan error, 1)
		go func() {
			errCh <- Send(comm.New(c1), key, want)
		}()

		raw, err := comm.New(c2).Receive()
		if err != nil {
			t.Fatalf("comm.Receive err = %v", err)
		}
		if err := <-errCh; err != nil {
			t.Fatalf("encrypted Send err = %v", err)
		}

		// Wrong key -> crypt.Decrypt rejects
		if _, err := Decode(wrongKey, raw); err == nil {
			t.Fatal("Decode accepted message encrypted with a different key")
		}
		// Correct key -> succeeds
		got, err := Decode(key, raw)
		if err != nil {
			t.Fatalf("Decode(correct key) err = %v", err)
		}
		if got.Type != want.Type || got.Message != want.Message || got.Num != want.Num {
			t.Fatalf("decoded encrypted message = %+v, want %+v", got, want)
		}
	})

	t.Run("TC-INT-MSG-03_BVA_MaxJSONSizeAndBundleLimit", func(t *testing.T) {
		msg := Message{Type: TypeFileInfo, Message: strings.Repeat("a", 200)}
		rawJSON := []byte(msg.String())
		limit := len(rawJSON)

		// Boundary: exact maxJSONSize -> succeeds
		encoded, err := encodeWithLimit(nil, msg, limit)
		if err != nil {
			t.Fatalf("encodeWithLimit(exact) err = %v", err)
		}
		if _, err := DecodeWithLimit(nil, encoded, int64(limit)); err != nil {
			t.Fatalf("DecodeWithLimit(exact) err = %v", err)
		}
		// Boundary: maxJSONSize - 1 -> rejected on Encode and Decode
		if _, err := encodeWithLimit(nil, msg, limit-1); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("encodeWithLimit(limit-1) err = %v, want ErrMessageTooLarge", err)
		}
		if _, err := DecodeWithLimit(nil, encoded, int64(limit-1)); !errors.Is(err, compress.ErrDecompressedSizeExceeded) {
			t.Fatalf("DecodeWithLimit(limit-1) err = %v, want ErrDecompressedSizeExceeded", err)
		}

		// Bundle control message > 16 KiB -> rejected on Encode
		oversizedBundle := Message{
			Type:    TypeBundleOffer,
			Message: strings.Repeat("x", bundle.MaxControlBytes+1),
		}
		if _, err := Encode(nil, oversizedBundle); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("Encode(oversized bundle) err = %v, want ErrMessageTooLarge", err)
		}
		// Craft compressed oversized bundle bypassing Encode -> Decode must still reject!
		crafted := compress.Compress([]byte(oversizedBundle.String()))
		if _, err := Decode(nil, crafted); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("Decode(crafted oversized bundle) err = %v, want ErrMessageTooLarge", err)
		}

		// Oversized non-bundle JSON (>16 KiB) with invalid JSON -> Decode unmarshal error
		badBigJSON := compress.Compress([]byte("{" + strings.Repeat(" ", bundle.MaxControlBytes+10)))
		if _, err := Decode(nil, badBigJSON); err == nil {
			t.Fatal("Decode accepted malformed >16KiB JSON")
		}

		// Send propagates Encode error (invalid AES key)
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()
		if err := Send(comm.New(c1), []byte("bad-key"), msg); err == nil {
			t.Fatal("Send expected error for invalid AES key length")
		}
	})
}
