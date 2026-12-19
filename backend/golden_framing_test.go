package main

// golden_framing_test.go verifies the frame splitter (粘包 / 拆包 / 缓冲区) against
// the ORIGINAL tool: every frames.jsonl row gives us cmd, frame_len and the
// exact body bytes it extracted from real traffic, so a frame can be rebuilt and
// fed back through this build's extractor.

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"path/filepath"
	"testing"
)

// rebuildFrame rebuilds the wire frame for a captured body.
//
// The layout recovered from the original source is:
//
//	[0:4] declared length, total = declared + 4
//	[4:8] cmd id
//	[12:] body (starting with the type byte)
//
// so a frame is 12 header bytes + len(body), and declared = 8 + len(body).
func rebuildFrame(cmd int, body []byte) []byte {
	buf := make([]byte, 12+len(body))
	binary.BigEndian.PutUint32(buf[0:4], uint32(8+len(body)))
	binary.BigEndian.PutUint32(buf[4:8], uint32(cmd))
	copy(buf[12:], body)
	return buf
}

// TestGoldenFramingRoundTrip rebuilds every complete captured frame and checks
// that the extractor recovers exactly the original cmd, length and body.
func TestGoldenFramingRoundTrip(t *testing.T) {
	files, _ := filepath.Glob("testdata/golden/*_frames.jsonl")
	if len(files) == 0 {
		t.Skip("no golden captures")
	}

	var checked, ok int
	for _, path := range files {
		for _, g := range loadGolden(t, path) {
			body, err := hex.DecodeString(g.BodyHex)
			if err != nil || len(body) == 0 || len(body) != g.FrameLen-12 {
				continue // truncated sample
			}
			// data_type 0 = client→server login frame. Those carry no type byte
			// and are binary in the middle, so the original's extractor rejects
			// them too (isPrintableText fails); they are out of scope here.
			if g.DataType == 0 {
				continue
			}
			checked++

			frame := rebuildFrame(g.Cmd, body)
			start, frameLen, cmd, gotBody := extractStructuredPacket(frame)
			if start != 0 || cmd != g.Cmd || frameLen != len(frame) || !bytes.Equal(gotBody, body) {
				t.Fatalf("%s cmd=%d: start=%d cmd=%d len=%d/%d bodyEq=%v",
					filepath.Base(path), g.Cmd, start, cmd, frameLen, len(frame), bytes.Equal(gotBody, body))
			}
			ok++
		}
	}
	t.Logf("重建并回放 %d/%d 帧，全部一致", ok, checked)
}

// TestGoldenStickyPackets feeds many real frames through one stream buffer in a
// single payload, i.e. the 粘包 case, and requires every frame to come back in
// order with its exact body.
func TestGoldenStickyPackets(t *testing.T) {
	files, _ := filepath.Glob("testdata/golden/*_frames.jsonl")
	if len(files) == 0 {
		t.Skip("no golden captures")
	}

	// collect up to 50 complete frames from live traffic
	var bodies [][]byte
	var cmds []int
	for _, path := range files {
		for _, g := range loadGolden(t, path) {
			body, err := hex.DecodeString(g.BodyHex)
			if err != nil || len(body) == 0 || len(body) != g.FrameLen-12 || g.DataType == 0 {
				continue
			}
			bodies = append(bodies, body)
			cmds = append(cmds, g.Cmd)
			if len(bodies) >= 50 {
				break
			}
		}
		if len(bodies) >= 50 {
			break
		}
	}
	if len(bodies) < 5 {
		t.Skip("not enough complete frames")
	}

	var stream []byte
	for i := range bodies {
		stream = append(stream, rebuildFrame(cmds[i], bodies[i])...)
	}

	streamMu.Lock()
	streamBuffers = map[string]*streamState{}
	streamMu.Unlock()

	pkts := takeFrames("sticky-test", stream)
	if len(pkts) != len(bodies) {
		t.Fatalf("粘包: 期望 %d 帧, 实际 %d 帧", len(bodies), len(pkts))
	}
	for i, p := range pkts {
		if p.cmdID != cmds[i] {
			t.Fatalf("第 %d 帧 cmd=%d 期望 %d", i, p.cmdID, cmds[i])
		}
		if !bytes.Equal(p.body, bodies[i]) {
			t.Fatalf("第 %d 帧 body 不一致", i)
		}
	}
	t.Logf("粘包: %d 帧一次性投递, 全部按序还原", len(bodies))
}

// TestSplitPackets feeds the same stream one frame at a time, cut at awkward
// boundaries, i.e. the 拆包 case.
func TestSplitPackets(t *testing.T) {
	files, _ := filepath.Glob("testdata/golden/*_frames.jsonl")
	if len(files) == 0 {
		t.Skip("no golden captures")
	}

	var bodies [][]byte
	var cmds []int
	for _, path := range files {
		for _, g := range loadGolden(t, path) {
			body, err := hex.DecodeString(g.BodyHex)
			if err != nil || len(body) == 0 || len(body) != g.FrameLen-12 {
				continue
			}
			bodies = append(bodies, body)
			cmds = append(cmds, g.Cmd)
			if len(bodies) >= 8 {
				break
			}
		}
		if len(bodies) >= 8 {
			break
		}
	}
	if len(bodies) < 3 {
		t.Skip("not enough complete frames")
	}

	var stream []byte
	for i := range bodies {
		stream = append(stream, rebuildFrame(cmds[i], bodies[i])...)
	}

	streamMu.Lock()
	streamBuffers = map[string]*streamState{}
	streamMu.Unlock()

	// feed it in 7-byte chunks so headers straddle packet boundaries
	var got []extractedPacket
	for off := 0; off < len(stream); off += 7 {
		end := off + 7
		if end > len(stream) {
			end = len(stream)
		}
		got = append(got, takeFrames("split-test", stream[off:end])...)
	}

	if len(got) != len(bodies) {
		t.Fatalf("拆包: 期望 %d 帧, 实际 %d 帧", len(bodies), len(got))
	}
	for i, p := range got {
		if p.cmdID != cmds[i] || !bytes.Equal(p.body, bodies[i]) {
			t.Fatalf("第 %d 帧不一致", i)
		}
	}
	t.Logf("拆包: %d 帧按 7 字节切片投递, 全部正确重组", len(bodies))
}

// TestStreamBufferCap checks the 1 MiB tail-trim behaviour.
func TestStreamBufferCap(t *testing.T) {
	streamMu.Lock()
	streamBuffers = map[string]*streamState{}
	streamMu.Unlock()

	// junk that never forms a frame, so it stays buffered
	junk := bytes.Repeat([]byte{0x00}, 300*1024)
	for i := 0; i < 5; i++ {
		takeFrames("cap-test", junk)
	}

	streamMu.Lock()
	size := len(streamBuffers["cap-test"].data)
	streamMu.Unlock()

	if size > streamMaxBuffer {
		t.Fatalf("缓冲区没有被裁剪: %d > %d", size, streamMaxBuffer)
	}
	t.Logf("缓冲区上限生效: 保留 %d 字节 (上限 %d)", size, streamMaxBuffer)
}
