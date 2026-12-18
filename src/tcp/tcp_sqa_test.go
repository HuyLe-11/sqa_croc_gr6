package tcp

import (
	"bytes"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/crypt"
	"github.com/schollz/croc/v11/src/message"
)

// TestSQA_Integration_TCP_RelayRoomMatching tests Level-5 integration of
// tcp Relay + comm + crypt + message.
func TestSQA_Integration_TCP_RelayRoomMatching(t *testing.T) {
	t.Run("TC-INT-TCP-01_PairedRoomRelaysEncryptedMessage", func(t *testing.T) {
		_, address, stopServer := startConfiguredTestServer(t)
		defer stopServer()

		c1, banner, ipaddr, err := ConnectToTCPServer(address, "pass123", "sqa-room-1")
		if err != nil {
			t.Fatalf("client1 connect err = %v", err)
		}
		defer c1.Close()
		if banner == "" || ipaddr == "" {
			t.Fatalf("unexpected empty relay handshake metadata: banner=%q ip=%q", banner, ipaddr)
		}

		c2, _, _, err := ConnectToTCPServer(address, "pass123", "sqa-room-1")
		if err != nil {
			t.Fatalf("client2 connect err = %v", err)
		}
		defer c2.Close()

		key, _, err := crypt.New([]byte("shared-session-secret"), []byte("saltsalt"))
		if err != nil {
			t.Fatal(err)
		}
		want := message.Message{
			Type:    message.TypeFileInfo,
			Message: "relay-verified-payload",
			Num:     7,
		}
		if err := message.Send(c2, key, want); err != nil {
			t.Fatalf("c2 send err = %v", err)
		}

		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			raw, err := c1.Receive()
			if err != nil {
				t.Fatalf("c1 receive err = %v", err)
			}
			if bytes.Equal(raw, []byte{1}) {
				continue // skip relay keepalive byte
			}
			got, err := message.Decode(key, raw)
			if err != nil {
				t.Fatalf("c1 decode err = %v", err)
			}
			if got.Type != want.Type || got.Message != want.Message || got.Num != want.Num {
				t.Fatalf("relayed message = %+v, want %+v", got, want)
			}
			return
		}
		t.Fatal("timed out waiting for relayed message")
	})

	t.Run("TC-INT-TCP-02_WrongRelayPasswordRejected", func(t *testing.T) {
		_, address, stopServer := startConfiguredTestServer(t)
		defer stopServer()

		c, _, _, err := ConnectToTCPServer(address, "wrong-password", "sqa-room-auth")
		if err == nil {
			c.Close()
			t.Fatal("expected relay to reject wrong password")
		}
	})

	t.Run("TC-INT-TCP-03_BVA_MaxRoomsOpenEvictsOldest", func(t *testing.T) {
		// BVA: invalid maxRoomsOpen <= 0 rejected
		if err := WithMaxRoomsOpen(0)(newDefaultServer()); err == nil {
			t.Fatal("WithMaxRoomsOpen(0) expected error")
		}
		if err := WithMaxRoomsOpen(-1)(newDefaultServer()); err == nil {
			t.Fatal("WithMaxRoomsOpen(-1) expected error")
		}

		// Valid boundary maxRoomsOpen=1: opening a 2nd room evicts the oldest waiting room
		s, address, stopServer := startConfiguredTestServer(t, WithMaxRoomsOpen(1))
		defer stopServer()

		first, _, _, err := ConnectToTCPServer(address, "pass123", "room-slot-1")
		if err != nil {
			t.Fatalf("first waiting room failed: %v", err)
		}
		defer first.Close()

		second, _, _, err := ConnectToTCPServer(address, "pass123", "room-slot-2")
		if err != nil {
			t.Fatalf("second waiting room failed: %v", err)
		}
		defer second.Close()

		// Oldest occupant should be disconnected by eviction policy (skip any keepalive byte)
		evicted := make(chan error, 1)
		go func() {
			for {
				payload, recvErr := first.Receive()
				if recvErr != nil {
					evicted <- recvErr
					return
				}
				if !bytes.Equal(payload, []byte{1}) {
					evicted <- nil
					return
				}
			}
		}()
		select {
		case recvErr := <-evicted:
			if recvErr == nil {
				t.Fatal("expected oldest waiting room to be evicted and closed")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for oldest waiting room eviction")
		}

		s.rooms.Lock()
		roomCount := len(s.rooms.rooms)
		s.rooms.Unlock()
		if roomCount != 1 {
			t.Fatalf("active room count = %d, want 1", roomCount)
		}
	})
}
