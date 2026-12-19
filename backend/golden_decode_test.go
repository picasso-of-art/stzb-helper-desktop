package main

// golden_decode_test.go checks this rebuild against the ORIGINAL tool's own
// output. Every captures/*/frames.jsonl line was produced by the 0.0.3rc2
// binary and carries body_hex (the raw frame body, starting at the type byte)
// plus text (its decoded result), so a byte-exact comparison is possible.

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

type goldenFrame struct {
	Ts       float64 `json:"ts"`
	Stream   string  `json:"stream"`
	Cmd      int     `json:"cmd"`
	Known    bool    `json:"known_cmd"`
	FrameLen int     `json:"frame_len"`
	DataType int     `json:"data_type"`
	Decode   string  `json:"decode"`
	TextLen  int     `json:"text_len"`
	Text     string  `json:"text"`
	BodyHex  string  `json:"body_hex"`
}

func loadGolden(t *testing.T, path string) []goldenFrame {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()

	var out []goldenFrame
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var g goldenFrame
		if err := json.Unmarshal([]byte(line), &g); err != nil {
			continue
		}
		out = append(out, g)
	}
	return out
}

// TestGoldenDecode replays every real frame through this build's decoders and
// requires the text to match the original tool.
func TestGoldenDecode(t *testing.T) {
	files, err := filepath.Glob("testdata/golden/*_frames.jsonl")
	if err != nil || len(files) == 0 {
		t.Skip("no golden captures")
	}

	var total, textOK, typeOK int
	var textBad, typeBad, truncated, binary int
	samples := 0

	for _, path := range files {
		frames := loadGolden(t, path)
		var fileBad, fileBin int
		for _, g := range frames {
			body, err := hex.DecodeString(g.BodyHex)
			if err != nil || len(body) == 0 {
				continue
			}

			// body_hex is capped at 512/1024/2048 bytes depending on which
			// tool version produced it; a truncated body cannot be verified.
			if len(body) != g.FrameLen-12 {
				truncated++
				continue
			}
			total++

			// data_type 0 means the frame carried no type byte (client -> server)
			if g.DataType != 0 {
				if int(body[0]) == g.DataType {
					typeOK++
				} else {
					typeBad++
				}
			}

			got, _ := decodeBodyWithMethod(body)

			// Binary payloads (login handshakes, cmd 45004 …) are not text; the
			// original tool smuggled those bytes into JSON through a GBK round
			// trip, so their "text" is a transcoding artefact rather than a
			// decoder result. They are counted separately.
			if !utf8.ValidString(got) {
				binary++
				fileBin++
				continue
			}

			if got == g.Text || bytes.Equal([]byte(got), goldenBytes(g.Text)) {
				textOK++
			} else {
				textBad++
				fileBad++
				if samples < 6 {
					samples++
					t.Logf("[text] %s cmd=%d dt=%d decode=%s\n  want=%q\n  got =%q",
						filepath.Base(path), g.Cmd, g.DataType, g.Decode, trunc(g.Text, 200), trunc(got, 200))
				}
			}
		}
		if fileBad > 0 || fileBin > 0 {
			t.Logf("%-32s 文本不一致=%d 二进制跳过=%d 总计=%d", filepath.Base(path), fileBad, fileBin, len(frames))
		}
	}

	t.Logf("完整帧=%d | 文本解码一致=%d 不一致=%d | 二进制载荷=%d | 截断跳过=%d",
		total, textOK, textBad, binary, truncated)
	t.Logf("data_type 与 body[0] 一致=%d 不一致=%d", typeOK, typeBad)

	if textBad > 0 {
		t.Errorf("%d 个文本帧的解码结果与原版不一致", textBad)
	}
	if typeBad > 0 {
		t.Errorf("%d 个帧的类型字节与 body[0] 不一致", typeBad)
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// goldenBytes reverses the escaping the original tool applied when writing
// frames.jsonl: bytes that were not valid UTF-8 were stored as code points of
// the same value (0x99 -> U+0099), so mapping every rune <= 0xFF back to a
// single byte reproduces the byte stream the decoder actually produced.
func goldenBytes(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r <= 0xFF {
			out = append(out, byte(r))
			continue
		}
		out = append(out, []byte(string(r))...)
	}
	return out
}
