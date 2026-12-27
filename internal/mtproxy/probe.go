package mtproxy

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Check live-tests one proxy: resolve to a public address only, connect,
// and complete an MTProto req_pq_multi handshake through the proxy's
// obfuscated transport. It returns the handshake latency.
func Check(ctx context.Context, p domain.MTProxy) (time.Duration, error) {
	key, padded, fakeTLSDomain, ok := SecretParts(p.Secret)
	if !ok {
		return 0, fmt.Errorf("invalid secret")
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	start := time.Now()
	ip, err := resolvePublic(ctx, p.Server)
	if err != nil {
		return 0, err
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), fmt.Sprint(p.Port)))
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	deadline := time.Now().Add(5 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	if fakeTLSDomain != "" {
		// Fake TLS: the proxy impersonates the camouflage domain. The
		// certificate is not verifiable by design, so verification is off;
		// the MTProto handshake inside still proves the secret.
		tlsConn := tls.Client(conn, &tls.Config{ServerName: fakeTLSDomain, InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}) //nolint:gosec
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return 0, fmt.Errorf("fake TLS handshake: %w", err)
		}
		conn = tlsConn
	}
	if err := handshake(conn, key, padded || fakeTLSDomain != ""); err != nil {
		return 0, err
	}
	return time.Since(start), nil
}

func resolvePublic(ctx context.Context, host string) (net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if !IsPublicIP(ip) {
			return nil, fmt.Errorf("non-public address refused")
		}
		return ip, nil
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, addr := range addrs {
		if !IsPublicIP(addr.IP) {
			return nil, fmt.Errorf("host resolves to a non-public address, refused")
		}
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("host did not resolve")
	}
	return addrs[0].IP, nil
}

// handshake sends the 64-byte obfuscated-transport init followed by an
// unencrypted req_pq_multi and verifies the resPQ answer.
func handshake(conn net.Conn, secret []byte, padded bool) error {
	init := make([]byte, 64)
	for {
		if _, err := rand.Read(init); err != nil {
			return err
		}
		// Avoid byte patterns a middlebox or the proxy itself rejects.
		first := binary.LittleEndian.Uint32(init[:4])
		if init[0] != 0xef && first != 0x44414548 && first != 0x54534f50 &&
			first != 0x20544547 && first != 0x4954504f && first != 0xeeeeeeee &&
			first != 0xdddddddd && first != 0x02010316 {
			break
		}
	}
	tag := uint32(0xeeeeeeee) // intermediate
	if padded {
		tag = 0xdddddddd // padded intermediate
	}
	binary.LittleEndian.PutUint32(init[56:60], tag)
	binary.LittleEndian.PutUint16(init[60:62], 2) // DC 2

	encKey := sha256.Sum256(append(append([]byte{}, init[8:40]...), secret...))
	block, err := aes.NewCipher(encKey[:])
	if err != nil {
		return err
	}
	enc := cipher.NewCTR(block, init[40:56])
	encrypted := make([]byte, 64)
	enc.XORKeyStream(encrypted, init)
	wire := append(append([]byte{}, init[:56]...), encrypted[56:64]...)

	// req_pq_multi in an unencrypted MTProto message.
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	payload := make([]byte, 0, 40)
	payload = append(payload, make([]byte, 8)...) // auth_key_id = 0
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], uint64(time.Now().Unix())<<32)
	payload = append(payload, tmp[:]...)
	binary.LittleEndian.PutUint32(tmp[:4], 20)
	payload = append(payload, tmp[:4]...)
	binary.LittleEndian.PutUint32(tmp[:4], 0xbe7e8ef1) // req_pq_multi
	payload = append(payload, tmp[:4]...)
	payload = append(payload, nonce...)

	frame := framePacket(payload, padded)
	enc.XORKeyStream(frame, frame)
	if _, err := conn.Write(append(wire, frame...)); err != nil {
		return err
	}

	// The answer stream uses keys from the reversed 48-byte prekey+IV
	// block of our own init; there is no server init message.
	rev := reversed(init[8:56])
	decKey := sha256.Sum256(append(append([]byte{}, rev[:32]...), secret...))
	decBlock, err := aes.NewCipher(decKey[:])
	if err != nil {
		return err
	}
	dec := cipher.NewCTR(decBlock, rev[32:48])
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return fmt.Errorf("no answer from proxy: %w", err)
	}
	dec.XORKeyStream(header, header)
	length := int(binary.LittleEndian.Uint32(header) & 0x7fffffff)
	if length < 24 || length > 1<<20 {
		return fmt.Errorf("invalid answer length %d", length)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(conn, body); err != nil {
		return err
	}
	dec.XORKeyStream(body, body)
	// Unencrypted message: auth_key_id(8) message_id(8) length(4) then
	// the resPQ constructor.
	if binary.LittleEndian.Uint32(body[20:24]) != 0x05162463 {
		return fmt.Errorf("answer is not resPQ")
	}
	return nil
}

func framePacket(payload []byte, padded bool) []byte {
	padding := 0
	if padded {
		padding = 8 // any 0-15; the inner message length delimits the payload
	}
	frame := make([]byte, 4+len(payload)+padding)
	length := uint32(len(payload) + padding)
	binary.LittleEndian.PutUint32(frame[:4], length)
	copy(frame[4:], payload)
	if padding > 0 {
		_, _ = rand.Read(frame[4+len(payload):])
	}
	return frame
}

func reversed(in []byte) []byte {
	out := make([]byte, len(in))
	for i, b := range in {
		out[len(in)-1-i] = b
	}
	return out
}
