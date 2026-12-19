package main

import (
	"log"
	"strings"

	"stzbHelper/global"
	"stzbHelper/model"
)

// like wraps a user keyword for a LIKE '%x%' comparison.
func like(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "%"
	}
	return "%" + s + "%"
}

func noDB() string {
	return global.Response{Message: "请先选择数据库"}.Error()
}

// -----------------------------------------------------------------------------
// union members
// -----------------------------------------------------------------------------

// GetTeamUser returns the whole union roster, most contribution first.
func (a *App) GetTeamUser() string {
	if db == nil {
		return noDB()
	}
	var rows []model.TeamUser
	if err := db.Order("contribute_total DESC").Find(&rows).Error; err != nil {
		return global.Response{Message: "读取成员列表失败: " + err.Error()}.Error()
	}
	return global.Response{Data: rows}.Success()
}

// GetTeamGroup returns the distinct group names used by the roster.
func (a *App) GetTeamGroup() string {
	if db == nil {
		return noDB()
	}
	var groups []string
	if err := db.Model(&model.TeamUser{}).
		Distinct().Pluck("`group`", &groups).Error; err != nil {
		return global.Response{Message: "读取分组失败: " + err.Error()}.Error()
	}
	out := make([]string, 0, len(groups))
	for _, g := range groups {
		if strings.TrimSpace(g) != "" {
			out = append(out, g)
		}
	}
	return global.Response{Data: out}.Success()
}

// GetGroupWu aggregates 武勋 (wu) per group.
// GetGroupWu returns this week's 分组武勋 snapshot.
//
// The original keeps it in the group_wu_stats table, refreshed whenever the
// alliance roster (cmd 103) is parsed. If the table is still empty (a fresh
// database that has not seen a roster push yet) it is computed on the fly so the
// page is not blank.
func (a *App) GetGroupWu() string {
	if db == nil {
		return noDB()
	}

	snapshot, err := model.GetGroupWuStats()
	if err != nil {
		return global.Response{Message: "获取分组武勋数据失败: " + err.Error()}.Error()
	}
	if len(snapshot) == 0 {
		if err := model.RefreshGroupWuStats(); err != nil {
			return global.Response{Message: "获取分组武勋数据失败: " + err.Error()}.Error()
		}
		snapshot, err = model.GetGroupWuStats()
		if err != nil {
			return global.Response{Message: "获取分组武勋数据失败: " + err.Error()}.Error()
		}
	}

	rows := make([]GroupWu, 0, len(snapshot))
	for _, r := range snapshot {
		rows = append(rows, GroupWu{
			Group:       r.Group,
			MemberCount: r.MemberCount,
			TotalWu:     r.TotalWu,
			AverageWu:   float64(r.AverageWu),
			ZeroWuCount: r.ZeroWuCount,
		})
	}
	return global.Response{Data: rows}.Success()
}

// -----------------------------------------------------------------------------
// player teams
// -----------------------------------------------------------------------------

// GetPlayerTeam pages through the deduplicated best-team-per-player view.
// GetPlayerTeam reads the player_team cache, exactly like the original
// GetPlayerTeams: the table is rebuilt from battle_report, deduped by idu, and
// hp is always 0.
func (a *App) GetPlayerTeam(name, union, idu string, page, pageSize int) string {
	if db == nil {
		return noDB()
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}

	q := db.Model(&model.PlayerTeam{})
	if name != "" {
		q = q.Where("player_name LIKE ?", "%"+name+"%")
	}
	if union != "" {
		q = q.Where("union_name LIKE ?", "%"+union+"%")
	}
	if idu != "" {
		q = q.Where("idu LIKE ?", "%"+idu+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return global.Response{Message: "查询玩家队伍失败: " + err.Error()}.Error()
	}

	var rows []model.PlayerTeam
	if err := q.Order("time DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return global.Response{Message: "查询玩家队伍失败: " + err.Error()}.Error()
	}

	list := make([]PlayerTeam, 0, len(rows))
	for _, r := range rows {
		list = append(list, PlayerTeam{
			PlayerName:   r.PlayerName,
			BattleID:     int(r.BattleID),
			Hero1ID:      int(r.Hero1ID),
			Hero2ID:      int(r.Hero2ID),
			Hero3ID:      int(r.Hero3ID),
			Hero1Level:   int(r.Hero1Level),
			Hero2Level:   int(r.Hero2Level),
			Hero3Level:   int(r.Hero3Level),
			Hero1Star:    int(r.Hero1Star),
			Hero2Star:    int(r.Hero2Star),
			Hero3Star:    int(r.Hero3Star),
			TotalStar:    int(r.TotalStar),
			Hp:           int(r.Hp),
			AllSkillInfo: r.AllSkillInfo,
			Role:         r.Role,
			Time:         int(r.Time),
			Gear:         r.Gear,
			HeroType:     r.HeroType,
			Idu:          r.Idu,
		})
	}

	return global.Response{Data: map[string]interface{}{
		"list":  list,
		"total": total,
	}}.Success()
}

// winRateArgs builds the 22 positional parameters shared by both win-rate
// queries: [attacker levels x3, hp, defender levels x3, hp, 3 LIKEs] twice.
func winRateArgs(name, union, idu string, minLevel, minHp int) []interface{} {
	args := make([]interface{}, 0, 22)
	triple := []interface{}{minLevel, minLevel, minLevel, minHp}
	keys := []interface{}{like(name), like(union), like(idu)}
	args = append(args, triple...) // attacker levels + hp
	args = append(args, triple...) // defender levels + hp (filter)
	args = append(args, keys...)   // attacker name/union/idu
	args = append(args, triple...) // defender levels + hp
	args = append(args, triple...) // attacker levels + hp (filter)
	args = append(args, keys...)   // defender name/union/idu
	return args
}

func winRateBounds(minLevel, minHp int) (int, int) {
	if minLevel <= 0 {
		minLevel = 15
	}
	if minHp <= 0 {
		minHp = 10000
	}
	return minLevel, minHp
}

// GetTeamWinRate aggregates win/loss per (player, team), paginated in SQL.
//
// Argument order (verified against the live frontend): name, union, idu,
// page, pageSize, minLevel, minHp.
func (a *App) GetTeamWinRate(name, union, idu string, page, pageSize, minLevel, minHp int) string {
	log.Printf("GetTeamWinRate args: name=%q union=%q idu=%q page=%d pageSize=%d minLevel=%d minHp=%d",
		name, union, idu, page, pageSize, minLevel, minHp)
	if db == nil {
		return noDB()
	}
	minLevel, minHp = winRateBounds(minLevel, minHp)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	base := winRateArgs(name, union, idu, minLevel, minHp)

	var total int64
	if err := db.Raw(teamWinRateCTE+teamWinRateCountSQL, base...).Scan(&total).Error; err != nil {
		return global.Response{Message: "查询队伍胜率失败: " + err.Error()}.Error()
	}

	rows := make([]TeamWinRate, 0, pageSize)
	args := append(append([]interface{}{}, base...), pageSize, (page-1)*pageSize)
	if err := db.Raw(teamWinRateCTE+teamWinRatePageSQL, args...).Scan(&rows).Error; err != nil {
		return global.Response{Message: "查询队伍胜率失败: " + err.Error()}.Error()
	}

	log.Printf("查询队伍胜率: name=%s, union=%s, idu=%s, page=%d, total=%d, 结果: %d条",
		name, union, idu, page, total, len(rows))

	return global.Response{Data: map[string]interface{}{
		"list":  rows,
		"total": total,
	}}.Success()
}

// GetTeamWinRateByTeam aggregates win/loss per (hero1,hero2,hero3) team.
//
// Same argument order as GetTeamWinRate.
func (a *App) GetTeamWinRateByTeam(name, union, idu string, page, pageSize, minLevel, minHp int) string {
	log.Printf("GetTeamWinRateByTeam args: name=%q union=%q idu=%q page=%d pageSize=%d minLevel=%d minHp=%d",
		name, union, idu, page, pageSize, minLevel, minHp)
	if db == nil {
		return noDB()
	}
	minLevel, minHp = winRateBounds(minLevel, minHp)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	args := winRateArgs(name, union, idu, minLevel, minHp)

	var rows []TeamWinRateByTeam
	if err := db.Raw(teamWinRateByTeamCTE+teamWinRateByTeamPageSQL, args...).Scan(&rows).Error; err != nil {
		log.Println("查询队伍胜率(按队伍)失败:", err)
		return global.Response{Message: "查询队伍胜率失败: " + err.Error()}.Error()
	}

	total := len(rows)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageRows := rows[start:end]

	log.Printf("查询队伍胜率(按队伍): name=%s, union=%s, idu=%s, page=%d, total=%d, 结果: %d条",
		name, union, idu, page, total, len(pageRows))

	return global.Response{Data: map[string]interface{}{
		"list":  pageRows,
		"total": total,
	}}.Success()
}

// The 5028 数据 page was removed on request, so GetMapPacket5028Data /
// ClearMapPacket5028Data no longer exist and nothing is written to the
// map_packet_5028 table anymore.
