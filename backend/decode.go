package main

// decode.go: frame extraction and payload decoding, ported from the original
// 0.0.3rc2 source (packet_runtime_wails.go / parse.go), which was tuned against
// live traffic.
//
// Frame layout (confirmed by that source):
//
//	[0:4]  length, big endian, TOTAL length is this value + 4
//	[4:8]  cmd id, big endian (0 → fall back to uint16 at [10:12])
//	[12]   data type: 2 明文 / 3 zlib / 5 异或
//	[12:]  body, INCLUDING the type byte
//
// The 异或 ("xor") decoder is a single byte XOR with 0x98.

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"sync"
	"time"
	"unicode/utf8"
)

// -----------------------------------------------------------------------------
// decoders (body[0] is the type byte)
// -----------------------------------------------------------------------------

// xorKey is the type-5 obfuscation key (152 / 0x98).
const xorKey = 152

// DecodeType5 undoes the single byte XOR used by type 5 payloads.
func DecodeType5(data []byte) string {
	if len(data) == 0 || data[0] != dataTypeXor {
		return ""
	}
	result := make([]byte, len(data)-1)
	for i, v := range data[1:] {
		result[i] = v ^ xorKey
	}
	return string(result)
}

// DecodeType2 handles type 2 (明文, sometimes still zlib wrapped).
func DecodeType2(data []byte) string {
	if len(data) == 0 || data[0] != dataTypePlain {
		return ""
	}
	if d := extractAndInflateZlib(data[1:]); len(d) > 0 {
		return string(d)
	}
	return string(data[1:])
}

// DecodeType3 handles type 3 (zlib).
func DecodeType3(data []byte) string {
	if len(data) == 0 || data[0] != dataTypeZlib {
		return ""
	}
	if d := extractAndInflateZlib(data[1:]); len(d) > 0 {
		return string(d)
	}
	return string(data[1:])
}

// parseZlibData strips an optional leading type byte and inflates.
func parseZlibData(data []byte) []byte {
	if len(data) >= 1 && (data[0] == dataTypePlain || data[0] == dataTypeZlib) {
		data = data[1:]
	}
	if d := extractAndInflateZlib(data); len(d) > 0 {
		return d
	}
	return data
}

// extractAndInflateZlib tolerates up to 12 bytes of prefix before the stream.
func extractAndInflateZlib(data []byte) []byte {
	if len(data) < 2 {
		return nil
	}
	limit := len(data) - 1
	if limit > 12 {
		limit = 12
	}
	for i := 0; i < limit; i++ {
		if !looksLikeZlibHeader(data[i:]) {
			continue
		}
		if d := inflateZlib(data[i:]); len(d) > 0 {
			return d
		}
	}
	return nil
}

func looksLikeZlibHeader(data []byte) bool {
	if len(data) < 2 || data[0] != 120 {
		return false
	}
	switch data[1] {
	case 1, 94, 156, 218:
		return true
	}
	return false
}

func inflateZlib(data []byte) []byte {
	if len(data) < 2 || !looksLikeZlibHeader(data) {
		return nil
	}
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil && len(out) == 0 {
		return nil
	}
	return out
}

// decodeBodyWithMethod is decodeBody plus the name of the decoder that won,
// so tests can compare against the original tool's "decode" field.
func decodeBodyWithMethod(body []byte) (string, string) {
	if len(body) == 0 {
		return "", ""
	}
	if s := DecodeType3(body); s != "" {
		return s, "zlib"
	}
	if s := DecodeType2(body); s != "" {
		return s, "plain"
	}
	if s := DecodeType5(body); s != "" {
		return s, "xor"
	}
	if d := parseZlibData(body); len(d) > 0 && string(d) != string(body) {
		return string(d), "zlib"
	}
	return string(body), "plain"
}

// decodeBody decodes a frame body, trying zlib → plaintext → xor.
func decodeBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	if s := DecodeType3(body); s != "" {
		return s
	}
	if s := DecodeType2(body); s != "" {
		return s
	}
	if s := DecodeType5(body); s != "" {
		return s
	}
	if d := parseZlibData(body); len(d) > 0 && string(d) != string(body) {
		return string(d)
	}
	return string(body)
}

// -----------------------------------------------------------------------------
// frame extraction
// -----------------------------------------------------------------------------

type extractedPacket struct {
	cmdID    int
	body     []byte
	frameLen int
}

// looksLikePacketBody accepts the type byte or an obvious JSON/zlib start.
func looksLikePacketBody(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	switch body[0] {
	case dataTypePlain, dataTypeZlib, dataTypeXor, '[', '{':
		return true
	}
	return len(body) >= 2 && body[0] == 120 && body[1] == 156
}

// isPrintableText reports whether the payload is valid printable UTF-8.
func isPrintableText(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	for _, b := range data {
		switch {
		case b >= 0x20 && b < 0x7F:
		case b == '\n' || b == '\r' || b == '\t':
		case b >= 0x80:
		default:
			return false
		}
	}
	return utf8.Valid(data)
}

// extractStructuredPacket finds one frame in buf.
//
// It scans up to 64 bytes for a plausible header, which also drops the leading
// noise that shows up when a stream is joined mid-way.
func extractStructuredPacket(buf []byte) (start, frameLen, cmdID int, body []byte) {
	if len(buf) < frameHeaderLen {
		return 0, 0, 0, nil
	}

	limit := len(buf) - frameHeaderLen
	if limit > 64 {
		limit = 64
	}
	for s := 0; s <= limit; s++ {
		declared := int(binary.BigEndian.Uint32(buf[s : s+4]))
		total := declared + 4 // the original adds 4 to the declared length
		if total < frameHeaderLen || total > maxFrameLen {
			continue
		}
		if len(buf[s:]) < total {
			return s, 0, 0, nil // need more bytes
		}

		cmd := int(binary.BigEndian.Uint32(buf[s+4 : s+8]))
		if cmd <= 0 {
			if legacy := int(binary.BigEndian.Uint16(buf[s+10 : s+12])); legacy > 0 {
				cmd = legacy
			} else {
				continue
			}
		}

		if buf[s+12] == 0 {
			continue
		}

		// body starts AT the type byte
		payload := buf[s+12 : s+total]
		ok := looksLikePacketBody(payload)
		if !ok && s == 0 {
			// client→server frames may have no type byte and carry plain text
			ok = isPrintableText(payload)
		}
		if !ok {
			continue
		}
		return s, total, cmd, payload
	}
	return 0, 0, 0, nil
}

// isKnownCommandID is the small set the original used for the loose fallback.
func isKnownCommandID(cmd int) bool {
	switch cmd {
	case 92, 103, 700, 711, 724, 2100, 3686, 5026, 5028:
		return true
	}
	return false
}

// extractCommandPayloadLoose is the last resort when no structured frame parses.
func extractCommandPayloadLoose(payload []byte) (int, []byte) {
	if len(payload) < frameHeaderLen {
		return 0, nil
	}
	limit := len(payload) - frameHeaderLen
	if limit > 16 {
		limit = 16
	}
	for i := 0; i <= limit; i++ {
		cand := int(binary.BigEndian.Uint16(payload[i : i+2]))
		if !isKnownCommandID(cand) {
			continue
		}
		body := payload[i+2:]
		if !looksLikePacketBody(body) {
			continue
		}
		return cand, body
	}
	return 0, nil
}

// -----------------------------------------------------------------------------
// per-direction stream buffers
// -----------------------------------------------------------------------------

type streamState struct {
	data       []byte
	lastSeen   time.Time
	debugCount int
}

var (
	streamMu      sync.Mutex
	streamBuffers = map[string]*streamState{}
)

// Buffer tuning, copied verbatim from the original collectPackets.
const (
	streamIdleReset = 3 * time.Second  // reset a stream that went quiet this long
	streamMaxBuffer = 1 << 20          // keep at most the last 1 MiB
	streamCleanup   = 15 * time.Second // drop streams unused for this long
)

// takeFrames is a port of the original collectPackets: it appends the payload to
// the per-direction buffer, then extracts every complete frame it now holds.
//
// Sticky/partial packet handling matches the original exactly:
//   - a stream that has been quiet for > 3s is reset before appending
//   - the buffer is trimmed to its last 1 MiB when it grows past that
//   - extraction stops at the first incomplete frame and the remainder is kept
//   - leading noise is skipped by scanning up to 64 bytes for a valid header
func takeFrames(key string, payload []byte) []extractedPacket {
	if len(payload) == 0 {
		return nil
	}

	now := time.Now()

	streamMu.Lock()
	defer streamMu.Unlock()

	state := streamBuffers[key]
	if state == nil {
		state = &streamState{}
		streamBuffers[key] = state
	}

	if len(state.data) > 0 && now.Sub(state.lastSeen) > streamIdleReset {
		state.data = nil
		state.debugCount = 0
	}

	state.lastSeen = now
	state.data = append(state.data, payload...)
	if len(state.data) > streamMaxBuffer {
		state.data = append([]byte(nil), state.data[len(state.data)-streamMaxBuffer:]...)
	}

	var packets []extractedPacket
	for {
		start, frameLen, cmdID, body := extractStructuredPacket(state.data)
		if cmdID <= 0 || len(body) == 0 {
			break
		}
		if start > 0 {
			log.Printf("[STREAM] %s 丢弃前导噪音 %d 字节，命中 cmd=%d frameLen=%d", key, start, cmdID, frameLen)
		}

		packets = append(packets, extractedPacket{cmdID: cmdID, body: append([]byte(nil), body...), frameLen: frameLen})
		state.data = state.data[start+frameLen:]
	}

	if len(packets) == 0 {
		if cmdID, body := extractCommandPayloadLoose(payload); cmdID > 0 && len(body) > 0 {
			packets = append(packets, extractedPacket{cmdID: cmdID, body: append([]byte(nil), body...), frameLen: len(payload)})
		}
	}

	// drop streams that have gone quiet, as the original does
	for k, s := range streamBuffers {
		if now.Sub(s.lastSeen) > streamCleanup {
			delete(streamBuffers, k)
		}
	}

	return packets
}

// previewHex renders at most limit bytes as hex (used by stream debug logs).
func previewHex(data []byte, limit int) string {
	if len(data) == 0 {
		return ""
	}
	if len(data) > limit {
		data = data[:limit]
	}
	return fmt.Sprintf("%x", data)
}

// describeBody renders a short preview for the log.
func describeBody(body []byte) string {
	n := len(body)
	if n > 40 {
		n = 40
	}
	return fmt.Sprintf("% x", body[:n])
}
