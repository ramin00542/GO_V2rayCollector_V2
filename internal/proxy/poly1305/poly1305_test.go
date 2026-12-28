package poly1305

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// RFC 8439, section 2.5.2.
const (
	rfcKey = "85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b"
	rfcTag = "a8061dc1305136c6c22b8baf0c0127a9"
	rfcMsg = "Cryptographic Forum Research Group"
)

func rfcVectors(t *testing.T) (*[32]byte, []byte) {
	t.Helper()
	k, err := hex.DecodeString(rfcKey)
	if err != nil {
		t.Fatal(err)
	}
	tag, err := hex.DecodeString(rfcTag)
	if err != nil {
		t.Fatal(err)
	}
	var key [32]byte
	copy(key[:], k)
	return &key, tag
}

func TestSumRFC8439(t *testing.T) {
	key, want := rfcVectors(t)
	var got [16]byte
	Sum(&got, []byte(rfcMsg), key)
	if !bytes.Equal(got[:], want) {
		t.Fatalf("Sum = %x; want %x", got, want)
	}
	var mac [16]byte
	copy(mac[:], want)
	if !Verify(&mac, []byte(rfcMsg), key) {
		t.Fatal("Verify rejected the RFC tag")
	}
	mac[0] ^= 1
	if Verify(&mac, []byte(rfcMsg), key) {
		t.Fatal("Verify accepted a modified tag")
	}
	if Verify(&got, []byte(rfcMsg+"!"), key) {
		t.Fatal("Verify accepted a modified message")
	}
}

// Writing the message in pieces must give the same tag as Sum.
func TestMACStreamingMatchesSum(t *testing.T) {
	key, want := rfcVectors(t)
	m := New(key)
	msg := []byte(rfcMsg)
	for _, part := range [][]byte{msg[:1], msg[1:16], msg[16:17], msg[17:]} {
		if _, err := m.Write(part); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.Sum(nil); !bytes.Equal(got, want) {
		t.Fatalf("streaming Sum = %x; want %x", got, want)
	}
	if !m.Verify(want) {
		t.Fatal("MAC.Verify rejected the RFC tag")
	}
	if m.Size() != TagSize {
		t.Fatalf("Size = %d", m.Size())
	}
}
