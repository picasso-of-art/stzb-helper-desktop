package main

// reports_team_test.go: 同盟战报（reports 表）也要能派生出 player_team，
// 这样没开「详细战报」时队伍查询也能同步。

import (
	"testing"

	"stzbHelper/model"
)

func TestRefreshTeamFromReports(t *testing.T) {
	openSample(t)

	var reportCount int64
	db.Table("reports").Count(&reportCount)
	if reportCount == 0 {
		t.Skip("reports 表为空，先抓一次同盟战报")
	}

	before := model.CountPlayerTeam()
	if err := model.RefreshPlayerTeamFromReports(); err != nil {
		t.Fatalf("RefreshPlayerTeamFromReports: %v", err)
	}
	after := model.CountPlayerTeam()

	t.Logf("同盟战报 %d 条, player_team %d -> %d", reportCount, before, after)

	if after < before {
		t.Errorf("行数不应减少: %d -> %d", before, after)
	}
	if after == 0 {
		t.Error("没有派生出任何队伍")
	}

	// 派生出至少一条带武将的队伍
	var withHero int64
	db.Table("player_team").Where("hero1_id > 0").Count(&withHero)
	if withHero == 0 {
		t.Error("派生出的队伍没有武将 id")
	}
	t.Logf("含武将的队伍: %d", withHero)
}
