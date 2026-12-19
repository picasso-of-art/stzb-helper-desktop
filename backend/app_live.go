package main

// app_live.go holds the in-memory store for 战场实时监控, the only page that is
// fed straight from the packet stream instead of the database.
//
// 排行榜 (cmd 700) is NOT here: the original persists it into the power_rank
// table, so it lives in app_rank.go / parse_rank.go.

import (
	"fmt"
	"log"
	"strconv"
	"sync"

	"stzbHelper/model"
)

var (
	battleMu         sync.RWMutex
	battleMonitor    = BattleMonitorSnapshot{}
	battleMonitorSeq int
)

// addBattleMonitorRecord stores a march, replacing any earlier row with the same
// MainID so a repeated 5028 push does not pile up duplicates.
func addBattleMonitorRecord(rec BattleMonitorRecord) {
	battleMu.Lock()
	defer battleMu.Unlock()
	battleMonitorSeq++

	if rec.MainID != "" {
		for i := range battleMonitor.Rows {
			if battleMonitor.Rows[i].MainID == rec.MainID {
				rec.ID = battleMonitor.Rows[i].ID
				battleMonitor.Rows[i] = rec
				battleMonitor.UpdatedAt = getTimestamp()
				return
			}
		}
	}

	rec.ID = battleMonitorSeq
	battleMonitor.Rows = append(battleMonitor.Rows, rec)
	if len(battleMonitor.Rows) > 2000 {
		battleMonitor.Rows = append([]BattleMonitorRecord(nil), battleMonitor.Rows[len(battleMonitor.Rows)-2000:]...)
	}
	battleMonitor.Total = len(battleMonitor.Rows)
	active := 0
	for _, r := range battleMonitor.Rows {
		if r.MarchState == 0 || r.MarchState == 1 {
			active++
		}
	}
	battleMonitor.Active = active
	battleMonitor.UpdatedAt = getTimestamp()
}

// monitorTeam is the lineup shown in the 结果 column.
type monitorTeam struct {
	Label string
	Idu   string
}

// lookupMonitorTeams indexes player_team by idu and by player name.
func lookupMonitorTeams() (byIdu map[string]monitorTeam, byName map[string]monitorTeam) {
	byIdu = map[string]monitorTeam{}
	byName = map[string]monitorTeam{}
	if db == nil {
		return
	}
	var rows []model.PlayerTeam
	if err := db.Find(&rows).Error; err != nil {
		return
	}
	for _, r := range rows {
		t := monitorTeam{
			Label: formatTeamLabel(r),
			Idu:   r.Idu,
		}
		if r.Idu != "" {
			byIdu[r.Idu] = t
		}
		if r.PlayerName != "" {
			if _, ok := byName[r.PlayerName]; !ok {
				byName[r.PlayerName] = t
			}
		}
	}
	return
}

// formatTeamLabel renders 大营/中军/前锋 with hero names when known.
func formatTeamLabel(r model.PlayerTeam) string {
	h := func(id int64) string {
		if id == 0 {
			return "—"
		}
		if name, ok := heroNameOf(int(id)); ok {
			return name
		}
		return strconv.FormatInt(id, 10)
	}
	return fmt.Sprintf("%s / %s / %s", h(r.Hero1ID), h(r.Hero2ID), h(r.Hero3ID))
}

func getBattleMonitorSnapshot() BattleMonitorSnapshot {
	battleMu.RLock()
	defer battleMu.RUnlock()
	cp := battleMonitor
	cp.Rows = append([]BattleMonitorRecord(nil), battleMonitor.Rows...)
	return cp
}

func clearBattleMonitorData() {
	battleMu.Lock()
	battleMonitor = BattleMonitorSnapshot{}
	battleMu.Unlock()
}

// GetBattleMonitorData returns the monitored marches.
func (a *App) GetBattleMonitorData() string { return responseData(getBattleMonitorSnapshot()) }

// ClearBattleMonitorData empties them.
func (a *App) ClearBattleMonitorData() string {
	clearBattleMonitorData()
	log.Println("已清空战场监控")
	return responseOK("已清空", nil)
}
