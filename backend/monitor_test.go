package main

// monitor_test.go: replays every real cmd 5028 frame from the golden captures
// through the battle-monitor parser to see what it can actually extract.

import (
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"
)

func TestBattleMonitorFromReal5028(t *testing.T) {
	files, _ := filepath.Glob("testdata/golden/*_frames.jsonl")
	if len(files) == 0 {
		t.Skip("no golden captures")
	}

	clearBattleMonitorData()
	total := 0
	for _, path := range files {
		for _, g := range loadGolden(t, path) {
			if g.Cmd != 5028 {
				continue
			}
			body, err := hex.DecodeString(g.BodyHex)
			if err != nil || len(body) == 0 || len(body) != g.FrameLen-12 {
				continue
			}
			text, _ := decodeBodyWithMethod(body)
			trimmed := strings.TrimSpace(text)
			if !strings.HasPrefix(trimmed, "[") && !strings.HasPrefix(trimmed, "{") {
				continue
			}
			total++
			parseBattleMonitorPayload([]byte(text))
		}
	}

	snap := getBattleMonitorSnapshot()
	t.Logf("回放 %d 帧 5028, 解析出行军 %d 条", total, snap.Total)
	for i, r := range snap.Rows {
		if i >= 3 {
			break
		}
		t.Logf("  #%d main=%s %s -> %s 到达=%d 状态=%d 玩家=%s",
			r.ID, r.MainID, r.WidText, r.TargetWidText, r.ArriveTime, r.MarchState, r.AttackerName)
	}

	if snap.Total == 0 {
		t.Skip("这批样本里没有行军结构（需要玩家当时有部队在动）")
	}
}
