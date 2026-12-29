package proxy

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

// wsTestFrame builds a single unmasked server frame.
func wsTestFrame(fin bool, opcode byte, payload []byte) []byte {
	first := opcode
	if fin {
		first |= 0x80
	}
	frame := []byte{first}
	n := len(payload)
	switch {
	case n < 126:
		frame = append(frame, byte(n))
	case n < 65536:
		frame = append(frame, 126, byte(n>>8), byte(n))
	default:
		frame = append(frame, 127)
		for i := 7; i >= 0; i-- {
			frame = append(frame, byte(uint64(n)>>(8*i)))
		}
	}
	return append(frame, payload...)
}

func newFrameReader(frames ...[]byte) *wsConn {
	return &wsConn{reader: bufio.NewReader(bytes.NewReader(bytes.Join(frames, nil)))}
}

func TestWSFragmentedMessageIsReassembled(t *testing.T) {
	c := newFrameReader(
		wsTestFrame(false, 0x2, []byte("hello ")),
		wsTestFrame(false, 0x0, []byte("big ")),
		wsTestFrame(true, 0x0, []byte("world")),
	)
	const want = "hello big world"
	var got []byte
	for len(got) < len(want) {
		buf := make([]byte, 5)
		n, err := c.Read(buf)
		if err != nil {
			t.Fatalf("Read after %d bytes: %v", len(got), err)
		}
		got = append(got, buf[:n]...)
	}
	if string(got) != want {
		t.Fatalf("reassembled message = %q, want %q", got, want)
	}
	if len(c.fragments) != 0 {
		t.Fatalf("fragment buffer not cleared: %d bytes", len(c.fragments))
	}
}

func TestWSFragmentedMessageExceedingCapIsRejected(t *testing.T) {
	const chunk = 64 << 10
	c := newFrameReader(wsTestFrame(false, 0x0, make([]byte, chunk)))
	// Pretend earlier fragments already filled the buffer to half a chunk
	// short of the limit; the next continuation frame crosses it.
	c.fragments = make([]byte, wsMaxMessageSize-chunk/2)

	_, err := c.Read(make([]byte, 16))
	if err == nil || !strings.Contains(err.Error(), "websocket message exceeds") {
		t.Fatalf("oversized fragmented message error = %v; want message-too-large", err)
	}
	if c.fragments != nil {
		t.Fatalf("fragment buffer kept %d bytes after the error", len(c.fragments))
	}
}

func TestWSFragmentCapAllowsMessageUpToLimit(t *testing.T) {
	const chunk = 32 << 10
	prefix := wsMaxMessageSize - 2*chunk
	c := newFrameReader(
		wsTestFrame(false, 0x2, bytes.Repeat([]byte("a"), chunk)),
		wsTestFrame(true, 0x0, bytes.Repeat([]byte("b"), chunk)),
	)
	c.fragments = make([]byte, prefix) // earlier fragments of the same message

	total := prefix
	buf := make([]byte, 4096)
	for total < wsMaxMessageSize {
		n, err := c.Read(buf)
		if err != nil {
			t.Fatalf("Read after %d bytes: %v", total, err)
		}
		total += n
	}
	if total != wsMaxMessageSize {
		t.Fatalf("reassembled %d bytes, want exactly %d", total, wsMaxMessageSize)
	}
}
