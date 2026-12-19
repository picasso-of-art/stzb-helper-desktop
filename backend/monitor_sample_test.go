package main

import (
	"os"
	"testing"
)

// TestBattleMonitorSampleFile runs the parser on a real captured 5028 payload
// stored on disk, to validate the positional layout.
func TestBattleMonitorSampleFile(t *testing.T) {
	raw, err := os.ReadFile("testdata/monitor_5028_sample.json")
	if err != nil {
		t.Skip("no sample file")
	}

	clearBattleMonitorData()
	parseBattleMonitorPayload(raw)

	snap := getBattleMonitorSnapshot()
	t.Logf("解析出行军 %d 条", snap.Total)
	for i, r := range snap.Rows {
		if i >= 5 {
			break
		}
		t.Logf("  #%d main=%s %s -> %s 到达=%d 状态=%d 玩家=%s 同盟=%s",
			r.ID, r.MainID, r.WidText, r.TargetWidText, r.ArriveTime, r.MarchState, r.AttackerName, r.AttackUnionName)
	}
	if snap.Total == 0 {
		t.Fatal("真实样本里没有解析出行军")
	}
	for _, r := range snap.Rows {
		if r.ResultText == "" {
			t.Errorf("结果列为空: %+v", r)
		}
	}

	// 同一条记录重复推送只应保留一条
	before := snap.Total
	parseBattleMonitorPayload(raw)
	if after := getBattleMonitorSnapshot().Total; after != before {
		t.Errorf("重复推送应去重: before=%d after=%d", before, after)
	}
	t.Logf("去重生效: 重复解析后仍为 %d 条", before)
}

// TestBattleMonitorPositional pins the positional layout.
func TestBattleMonitorPositional(t *testing.T) {
	clearBattleMonitorData()

	// 玩家名/同盟名均为构造的假数据，只用于固定字段位置。
	payload := []byte(`[{11298:["示例攻击者",6740451,1002,0,0,0,[1002,0,"示例防守同盟"]]},{61708961:[6,11298,7480807,7480814,1793631608,1793631692,0,0,0,14,7420806]}]`)

	parseBattleMonitorPayload(payload)

	snap := getBattleMonitorSnapshot()
	if snap.Total != 1 {
		t.Fatalf("应解析出 1 条行军, 实际 %d", snap.Total)
	}
	r := snap.Rows[0]
	if r.MainID != "61708961" {
		t.Errorf("MainID: %q", r.MainID)
	}
	if r.Wid != 7480807 || r.TargetWid != 7480814 {
		t.Errorf("地块: %d -> %d", r.Wid, r.TargetWid)
	}
	if r.AttackerName != "示例攻击者" {
		t.Errorf("玩家名: %q", r.AttackerName)
	}
	if r.AttackUnionName != "示例防守同盟" {
		t.Errorf("同盟名: %q", r.AttackUnionName)
	}
	if r.ArriveTime != 1793631692 {
		t.Errorf("到达时间: %d", r.ArriveTime)
	}
}
