package mtproxy

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestExtract(t *testing.T) {
	ee := "ee" + strings.Repeat("ab", 16) + hex.EncodeToString([]byte("www.google.com"))
	text := `
<a href="https://t.me/proxy?server=proxy.example.com&amp;port=443&amp;secret=` + ee + `">connect</a>
tg://proxy?server=dd.example.com&port=8443&secret=dd` + strings.Repeat("cd", 16) + `
tg://proxy?server=10.0.0.5&port=443&secret=` + strings.Repeat("ab", 16) + `
tg://proxy?server=bad.example.com&port=99999&secret=` + strings.Repeat("ab", 16) + `
tg://proxy?server=bad2.example.com&port=443&secret=xyz
https://t.me/proxy?server=proxy.example.com&port=443&secret=` + ee + `
`
	// The private-IP link is refused and the duplicate ee link
	// collapses into one, leaving the ee and dd proxies.
	got := Extract(text, "telegram:test")
	if len(got) != 2 {
		t.Fatalf("Extract = %+v, want 2 proxies", got)
	}
	if got[0].Server != "proxy.example.com" || got[0].Port != 443 || got[0].Source != "telegram:test" {
		t.Fatalf("unexpected proxy %+v", got[0])
	}
	if link := Link(got[0]); !strings.HasPrefix(link, "https://t.me/proxy?") {
		t.Fatalf("Link = %s", link)
	}
}

func TestSecretParts(t *testing.T) {
	if _, padded, domainName, ok := SecretParts("dd" + strings.Repeat("01", 16)); !ok || !padded || domainName != "" {
		t.Fatal("dd secret misparsed")
	}
	ee := "ee" + strings.Repeat("01", 16) + hex.EncodeToString([]byte("cdn.example.com"))
	if key, _, domainName, ok := SecretParts(ee); !ok || len(key) != 16 || domainName != "cdn.example.com" {
		t.Fatal("ee secret misparsed")
	}
	if _, _, _, ok := SecretParts("ee" + strings.Repeat("01", 16)); ok {
		t.Fatal("ee secret without domain accepted")
	}
}

// fakeServer speaks just enough MTProto proxy to answer req_pq_multi.
func fakeServer(t *testing.T, secret []byte) (addr string, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		init := make([]byte, 64)
		if _, err := io.ReadFull(conn, init); err != nil {
			return
		}
		decKey := sha256.Sum256(append(append([]byte{}, init[8:40]...), secret...))
		block, _ := aes.NewCipher(decKey[:])
		dec := cipher.NewCTR(block, init[40:56])
		plain := make([]byte, 64)
		dec.XORKeyStream(plain, init)
		header := make([]byte, 4)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		dec.XORKeyStream(header, header)
		length := int(binary.LittleEndian.Uint32(header) & 0x7fffffff)
		body := make([]byte, length)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		dec.XORKeyStream(body, body)
		if len(body) < 24 || binary.LittleEndian.Uint32(body[20:24]) != 0xbe7e8ef1 {
			return
		}
		// resPQ answer: send our own init first, then the encrypted frame.
		answer := make([]byte, 0, 64)
		answer = append(answer, make([]byte, 8)...)
		var tmp [8]byte
		binary.LittleEndian.PutUint64(tmp[:], uint64(time.Now().Unix())<<32)
		answer = append(answer, tmp[:]...)
		binary.LittleEndian.PutUint32(tmp[:4], 40)
		answer = append(answer, tmp[:4]...)
		binary.LittleEndian.PutUint32(tmp[:4], 0x05162463)
		answer = append(answer, tmp[:4]...)
		answer = append(answer, body[24:40]...) // nonce echo
		answer = append(answer, make([]byte, 16)...)
		frame := make([]byte, 4+len(answer))
		binary.LittleEndian.PutUint32(frame[:4], uint32(len(answer)))
		copy(frame[4:], answer)
		rev := reversed(init[8:56])
		encKey := sha256.Sum256(append(append([]byte{}, rev[:32]...), secret...))
		encBlock, _ := aes.NewCipher(encKey[:])
		enc := cipher.NewCTR(encBlock, rev[32:48])
		enc.XORKeyStream(frame, frame)
		_, _ = conn.Write(frame)
	}()
	return ln.Addr().String(), func() { _ = ln.Close() }
}

func TestHandshakeAgainstFakeServer(t *testing.T) {
	secret, _ := hex.DecodeString(strings.Repeat("ab", 16))
	addr, stop := fakeServer(t, secret)
	defer stop()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := handshake(conn, secret, false); err != nil {
		t.Fatalf("handshake: %v", err)
	}
}

func TestCheckRefusesPrivateAddress(t *testing.T) {
	p := domain.MTProxy{Server: "127.0.0.1", Port: 443, Secret: strings.Repeat("ab", 16)}
	if _, err := Check(context.Background(), p); err == nil {
		t.Fatal("Check accepted a loopback proxy")
	}
}
