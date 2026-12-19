package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"strings"
	"testing"
)

// buildFrame builds a frame the way the game does: the declared length is the
// total length minus 4, cmd follows, type byte at offset 12, body after it.
func buildFrame(cmd, dataType int, body []byte) []byte {
	total := frameHeaderLen + len(body) // 13 header bytes are fixed
	buf := make([]byte, total)
	binary.BigEndian.PutUint32(buf[0:4], uint32(total-4))
	binary.BigEndian.PutUint32(buf[4:8], uint32(cmd))
	buf[12] = byte(dataType)
	copy(buf[frameHeaderLen:], body)
	return buf
}

func TestExtractStructuredPacket(t *testing.T) {
	body := []byte(`[{"a":1}]`)
	inner := append([]byte{dataTypePlain}, body...)
	frame := buildFrame(5028, dataTypePlain, inner)

	start, frameLen, cmd, gotBody := extractStructuredPacket(frame)
	if frameLen == 0 {
		t.Fatal("frame not recognised")
	}
	if start != 0 || cmd != 5028 {
		t.Fatalf("start=%d cmd=%d", start, cmd)
	}
	if frameLen != len(frame) {
		t.Fatalf("frameLen=%d want %d (declared+4)", frameLen, len(frame))
	}
	if gotBody[0] != dataTypePlain {
		t.Fatalf("body should start at the type byte, got %v", gotBody[0])
	}

	// two frames back to back
	two := append(append([]byte{}, frame...), frame...)
	st := &streamState{}
	_ = st
	streamMu.Lock()
	streamBuffers = map[string]*streamState{}
	streamMu.Unlock()

	pkts := takeFrames("test-stream", two)
	if len(pkts) != 2 {
		t.Fatalf("expected 2 frames, got %d", len(pkts))
	}
	if pkts[0].cmdID != 5028 || pkts[1].cmdID != 5028 {
		t.Fatalf("cmds: %d %d", pkts[0].cmdID, pkts[1].cmdID)
	}
}

func TestExtractStructuredPacketWithLeadingNoise(t *testing.T) {
	inner := append([]byte{dataTypePlain}, []byte(`{"k":1}`)...)
	frame := buildFrame(700, dataTypePlain, inner)
	noisy := append([]byte{0xaa, 0xbb, 0xcc}, frame...)

	start, frameLen, cmd, _ := extractStructuredPacket(noisy)
	if frameLen == 0 || cmd != 700 {
		t.Fatalf("noisy frame not recovered: start=%d len=%d cmd=%d", start, frameLen, cmd)
	}
	if start != 3 {
		t.Fatalf("expected 3 bytes of noise skipped, got %d", start)
	}
}

func TestDecodeType3(t *testing.T) {
	plain := []byte(`[{"hero":100001}]`)
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(plain)
	w.Close()

	body := append([]byte{dataTypeZlib}, z.Bytes()...)
	got := DecodeType3(body)
	if strings.TrimSpace(got) != string(plain) {
		t.Fatalf("type3 decode mismatch: %q", got)
	}

	// four leading bytes before the zlib stream must still work
	padded := append([]byte{dataTypeZlib, 0, 0, 0, 0}, z.Bytes()...)
	if got := DecodeType3(padded); strings.TrimSpace(got) != string(plain) {
		t.Fatalf("padded type3 decode mismatch: %q", got)
	}
}

// TestDecodeType5WithRealSample uses the first bytes of a type-5 frame captured
// from the live stream (cmd 2100 chat push).
func TestDecodeType5WithRealSample(t *testing.T) {
	cipher := []byte{0x05, 0xc3, 0xad, 0xab, 0xad, 0xa8, 0xad, 0xb4,
		0xa8, 0xb4, 0xa8, 0xb4, 0xa9, 0xa9, 0xaf, 0xad, 0xa0, 0xb4, 0xba}

	got := DecodeType5(cipher)
	t.Logf("decoded: %q", got)
	if got == "" {
		t.Fatal("type5 not decoded")
	}
	if !strings.HasPrefix(got, "[") {
		t.Fatalf("expected JSON array after xor 0x98, got %q", got)
	}
	for _, r := range got {
		if r < 0x20 || r > 0x7e {
			t.Fatalf("decoded text has non printable rune %q", r)
		}
	}

	// round trip: encode plain text then decode it again
	plain := `[123,"测试"]`
	enc := []byte{dataTypeXor}
	for i := 0; i < len(plain); i++ {
		enc = append(enc, plain[i]^xorKey)
	}
	if DecodeType5(enc) != plain {
		t.Fatal("xor round trip failed")
	}
}

func TestDecodeBodyDispatch(t *testing.T) {
	// plain
	if got := decodeBody(append([]byte{dataTypePlain}, []byte("hello")...)); got != "hello" {
		t.Fatalf("plain: %q", got)
	}
	// xor
	enc := []byte{dataTypeXor}
	for i := 0; i < len("abc"); i++ {
		enc = append(enc, "abc"[i]^xorKey)
	}
	if got := decodeBody(enc); got != "abc" {
		t.Fatalf("xor: %q", got)
	}
}
