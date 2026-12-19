package main

// group_wu_test.go: the 分组武勋 weekly snapshot is a derived table built from
// team_user; run it against the real captured database.

import (
	"testing"

	"stzbHelper/model"
)

func TestRefreshGroupWuStats(t *testing.T) {
	openSample(t)

	if err := model.RefreshGroupWuStats(); err != nil {
		t.Fatalf("RefreshGroupWuStats: %v", err)
	}

	rows, err := model.GetGroupWuStats()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("周快照为空")
	}

	t.Logf("第 %d 周, %d 个分组:", model.GetCurrentWeek(), len(rows))
	for i, r := range rows {
		if i >= 3 {
			break
		}
		t.Logf("  %s 人数=%d 总武勋=%d 平均=%d 零武勋=%d",
			r.Group, r.MemberCount, r.TotalWu, r.AverageWu, r.ZeroWuCount)
	}

	// 总量必须与 team_user 对得上
	var members, total int64
	db.Table("team_user").Count(&members)
	db.Table("team_user").Select("COALESCE(SUM(wu),0)").Scan(&total)
	var snapMembers, snapTotal int64
	for _, r := range rows {
		snapMembers += int64(r.MemberCount)
		snapTotal += int64(r.TotalWu)
	}
	if snapMembers != members {
		t.Errorf("人数合计不符: 快照 %d vs team_user %d", snapMembers, members)
	}
	if snapTotal != total {
		t.Errorf("总武勋不符: 快照 %d vs team_user %d", snapTotal, total)
	}

	// 重复刷新应替换本周数据而不是累加
	before := len(rows)
	if err := model.RefreshGroupWuStats(); err != nil {
		t.Fatal(err)
	}
	again, _ := model.GetGroupWuStats()
	if len(again) != before {
		t.Errorf("重复刷新应替换: before=%d after=%d", before, len(again))
	}
}
