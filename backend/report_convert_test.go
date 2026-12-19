package main

// report_convert_test.go: 同盟战报要能转存进 battle_report，
// 否则队伍胜率（只读 battle_report）看不到新数据。

import (
	"testing"

	"stzbHelper/model"
)

func TestConvertReportsToBattleReport(t *testing.T) {
	openSample(t)

	var reports []model.Report
	if err := db.Find(&reports).Error; err != nil {
		t.Fatal(err)
	}
	if len(reports) == 0 {
		t.Skip("reports 表为空")
	}

	var before int64
	db.Table("battle_report").Count(&before)

	if err := saveReportsAsBattleReports(reports); err != nil {
		t.Fatalf("转存失败: %v", err)
	}

	var after int64
	db.Table("battle_report").Count(&after)
	t.Logf("同盟战报 %d 条 -> battle_report %d -> %d", len(reports), before, after)

	// 胜率查询应当随之变化（走真实的 App 方法，参数顺序由它自己组装）
	m := decode(t, (&App{}).GetTeamWinRateByTeam("", "", "", 1, 100, 30, 20000))
	data, _ := m["data"].(map[string]interface{})
	total := 0
	if data != nil {
		if v, ok := data["total"].(float64); ok {
			total = int(v)
		}
	}
	t.Logf("按队伍胜率(等级>=30,兵力>=20000): %d 条", total)
	if total == 0 {
		t.Error("胜率查询没有结果")
	}

	// 同步刷新队伍缓存
	if err := model.RefreshPlayerTeamCache(); err != nil {
		t.Logf("刷新 player_team: %v", err)
	}
	t.Logf("player_team: %d 支", model.CountPlayerTeam())
}
