package main

// app_rank.go exposes the 势力值排行榜 that cmd 700 fills.
//
// The original keeps it in the power_rank table and serves it ordered by rank,
// so this build does the same instead of holding an in-memory snapshot.

import (
	"log"

	"stzbHelper/model"
)

// GetLeaderboardData returns the stored 势力值排行榜.
//
// The frontend still passes a kind; only "power" (势力榜) is produced by the
// game's cmd 700, so any other kind yields an empty list.
func (a *App) GetLeaderboardData(kind string) string {
	snap := LeaderboardSnapshot{
		Kind:      "power",
		UpdatedAt: getTimestamp(),
		Rows:      []LeaderboardPlayer{},
	}
	if kind != "" && kind != "power" {
		snap.Kind = kind
		return responseData(snap)
	}
	if db == nil {
		return responseData(snap)
	}

	rows, err := model.GetPowerRankList(300)
	if err != nil {
		log.Println("读取势力值排行榜失败:", err)
		return responseData(snap)
	}

	for _, r := range rows {
		snap.Rows = append(snap.Rows, LeaderboardPlayer{
			Rank:   r.Rank,
			Name:   r.PlayerName,
			UserID: int(r.PlayerID),
			Power:  int(r.PowerValue),
			Region: r.Region,
			// 州名在读取时按 region 现算，这样早期按旧映射写库的行也能显示正确名称
			RegionName: getRegionName(r.Region),
		})
	}
	snap.Total = len(snap.Rows)
	snap.RegionStat = buildRegionStat(snap.Rows)
	return responseData(snap)
}

// buildRegionStat aggregates the rows per 州.
func buildRegionStat(rows []LeaderboardPlayer) []LeaderboardRegionStat {
	counts := map[int]int{}
	for _, r := range rows {
		counts[r.Region]++
	}
	out := make([]LeaderboardRegionStat, 0, len(counts))
	for region, n := range counts {
		stat := LeaderboardRegionStat{Region: region, Count: n}
		if len(rows) > 0 {
			stat.Percent = float64(n) * 100 / float64(len(rows))
		}
		out = append(out, stat)
	}
	return out
}
