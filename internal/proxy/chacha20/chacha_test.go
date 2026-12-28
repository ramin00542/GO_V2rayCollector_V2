package chacha20

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testKey() []byte {
	key := make([]byte, KeySize)
	for i := range key {
		key[i] = byte(i)
	}
	return key
}

// RFC 8439, section 2.4.2: ChaCha20 encryption with initial counter 1.
func TestRFC8439Encryption(t *testing.T) {
	nonce := mustHex(t, "000000000000004a00000000")
	plaintext := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")
	want := mustHex(t, "6e2e359a2568f98041ba0728dd0d6981e97e7aec1d4360c20a27afccfd9fae0bf91b65c5524733ab8f593dabcd62b3571639d624e65152ab8f530c359f0861d807ca0dbf500d6a6156a38e088a22b65e52bc514d16ccf806818ce91ab77937365af90bbf74a35be6b40b8eedf2785e42874d")

	c, err := NewUnauthenticatedCipher(testKey(), nonce)
	if err != nil {
		t.Fatal(err)
	}
	c.SetCounter(1)
	got := make([]byte, len(plaintext))
	c.XORKeyStream(got, plaintext)
	if !bytes.Equal(got, want) {
		t.Fatalf("ciphertext = %x\nwant         %x", got, want)
	}

	// Decrypting is the same operation.
	d, _ := NewUnauthenticatedCipher(testKey(), nonce)
	d.SetCounter(1)
	back := make([]byte, len(got))
	d.XORKeyStream(back, got)
	if !bytes.Equal(back, plaintext) {
		t.Fatalf("decrypted = %q", back)
	}
}

// Encrypting in uneven pieces must give the same stream as one call, since
// the proxy code feeds data as it arrives from the network.
func TestXORKeyStreamInPieces(t *testing.T) {
	nonce := mustHex(t, "000000000000004a00000000")
	src := bytes.Repeat([]byte("0123456789abcdef"), 40) // 640 bytes, crosses block boundaries
	whole, _ := NewUnauthenticatedCipher(testKey(), nonce)
	want := make([]byte, len(src))
	whole.XORKeyStream(want, src)

	pieces, _ := NewUnauthenticatedCipher(testKey(), nonce)
	got := make([]byte, 0, len(src))
	for _, n := range []int{1, 63, 64, 65, 7, 200, 240} {
		buf := make([]byte, n)
		pieces.XORKeyStream(buf, src[len(got):len(got)+n])
		got = append(got, buf...)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("piecewise keystream differs from a single call")
	}
}

// draft-irtf-cfrg-xchacha-01, section 2.2.1: HChaCha20.
func TestHChaCha20(t *testing.T) {
	nonce := mustHex(t, "000000090000004a0000000031415927")
	want := mustHex(t, "82413b4227b27bfed30e42508a877d73a0f9e4d58a74a853c12ec41326d3ecdc")
	got, err := HChaCha20(testKey(), nonce)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("HChaCha20 = %x; want %x", got, want)
	}
}

func TestRejectsBadSizes(t *testing.T) {
	if _, err := NewUnauthenticatedCipher(make([]byte, 31), make([]byte, NonceSize)); err == nil {
		t.Fatal("short key accepted")
	}
	if _, err := NewUnauthenticatedCipher(testKey(), make([]byte, 11)); err == nil {
		t.Fatal("bad nonce accepted")
	}
	if _, err := HChaCha20(testKey(), make([]byte, 12)); err == nil {
		t.Fatal("HChaCha20 accepted a 12-byte nonce")
	}
}
