package model

// playerteam.go ports the original model/playerteam.go: a derived cache built
// from battle_report, deduped by idu (latest battle wins), one row per team.
//
// Notable original behaviours kept verbatim:
//   - rows belonging to npc battles are removed
//   - idu is truncated at the first comma
//   - hp is forced to 0 (the game never syncs it here)
//   - a newer battle does NOT overwrite an existing row if any hero id is 0
//   - gear is never filled from battle_report

import (
	"strconv"
	"strings"
)

// PlayerTeam is the cached team view used by the UI.
type PlayerTeam struct {
	ID           int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	PlayerName   string `json:"player_name" gorm:"column:player_name;index:idx_player_team"`
	Hero1ID      int64  `json:"hero1_id" gorm:"column:hero1_id;index:idx_player_team"`
	Hero2ID      int64  `json:"hero2_id" gorm:"column:hero2_id"`
	Hero3ID      int64  `json:"hero3_id" gorm:"column:hero3_id"`
	Hero1Level   int64  `json:"hero1_level" gorm:"column:hero1_level"`
	Hero2Level   int64  `json:"hero2_level" gorm:"column:hero2_level"`
	Hero3Level   int64  `json:"hero3_level" gorm:"column:hero3_level"`
	Hero1Star    int64  `json:"hero1_star" gorm:"column:hero1_star"`
	Hero2Star    int64  `json:"hero2_star" gorm:"column:hero2_star"`
	Hero3Star    int64  `json:"hero3_star" gorm:"column:hero3_star"`
	TotalStar    int64  `json:"total_star" gorm:"column:total_star"`
	Hp           int64  `json:"hp" gorm:"column:hp"`
	Gear         string `json:"gear" gorm:"column:gear"`
	HeroType     string `json:"hero_type" gorm:"column:hero_type"`
	Idu          string `json:"idu" gorm:"column:idu;index"`
	UnionName    string `json:"union_name" gorm:"column:union_name;index"`
	Time         int64  `json:"time" gorm:"column:time"`
	BattleID     int64  `json:"battle_id" gorm:"column:battle_id"`
	Role         string `json:"role" gorm:"column:role"`
	AllSkillInfo string `json:"all_skill_info" gorm:"column:all_skill_info"`
}

func (*PlayerTeam) TableName() string { return "player_team" }

type playerTeamCandidate struct {
	Key  string
	Data PlayerTeam
}

// normalizeIduPrefix keeps only the first segment of a comma separated idu.
func normalizeIduPrefix(idu string) string {
	idu = strings.TrimSpace(idu)
	if idu == "" {
		return ""
	}
	if comma := strings.Index(idu, ","); comma >= 0 {
		idu = idu[:comma]
	}
	return strings.TrimSpace(idu)
}

func makeAttackCandidate(r BattleReport) (playerTeamCandidate, bool) {
	if r.Npc == 1 {
		return playerTeamCandidate{}, false
	}
	idu := normalizeIduPrefix(r.AttackIdu)
	if idu == "" {
		return playerTeamCandidate{}, false
	}
	row := PlayerTeam{
		PlayerName:   r.AttackName,
		Hero1ID:      r.AttackHero1Id,
		Hero2ID:      r.AttackHero2Id,
		Hero3ID:      r.AttackHero3Id,
		Hero1Level:   r.AttackHero1Level,
		Hero2Level:   r.AttackHero2Level,
		Hero3Level:   r.AttackHero3Level,
		Hero1Star:    r.AttackHero1Star,
		Hero2Star:    r.AttackHero2Star,
		Hero3Star:    r.AttackHero3Star,
		TotalStar:    r.AttackTotalStar,
		Hp:           0,
		HeroType:     r.AttackHeroType,
		Idu:          idu,
		UnionName:    r.AttackUnionName,
		Time:         r.Time,
		BattleID:     r.BattleId,
		Role:         "attack",
		AllSkillInfo: r.AllSkillInfo,
		Gear:         "",
	}
	if !hasFullLineup(row) {
		return playerTeamCandidate{}, false
	}
	return playerTeamCandidate{Key: lineupKey(row), Data: row}, true
}

func makeDefendCandidate(r BattleReport) (playerTeamCandidate, bool) {
	if r.Npc == 1 {
		return playerTeamCandidate{}, false
	}
	idu := normalizeIduPrefix(r.DefendIdu)
	if idu == "" {
		return playerTeamCandidate{}, false
	}
	row := PlayerTeam{
		PlayerName:   r.DefendName,
		Hero1ID:      r.DefendHero1Id,
		Hero2ID:      r.DefendHero2Id,
		Hero3ID:      r.DefendHero3Id,
		Hero1Level:   r.DefendHero1Level,
		Hero2Level:   r.DefendHero2Level,
		Hero3Level:   r.DefendHero3Level,
		Hero1Star:    r.DefendHero1Star,
		Hero2Star:    r.DefendHero2Star,
		Hero3Star:    r.DefendHero3Star,
		TotalStar:    r.DefendTotalStar,
		Hp:           0,
		HeroType:     r.DefendHeroType,
		Idu:          idu,
		UnionName:    r.DefendUnionName,
		Time:         r.Time,
		BattleID:     r.BattleId,
		Role:         "defend",
		AllSkillInfo: r.AllSkillInfo,
		Gear:         "",
	}
	if !hasFullLineup(row) {
		return playerTeamCandidate{}, false
	}
	return playerTeamCandidate{Key: lineupKey(row), Data: row}, true
}

// lineupKey identifies a team by its owner AND its three heroes.
// 同一玩家 + 同一套大营/中军/前锋 = 同一支队伍；不同玩家阵容相同也要分开记。
func lineupKey(row PlayerTeam) string {
	return strings.TrimSpace(row.PlayerName) + "|" +
		strconv.FormatInt(row.Hero1ID, 10) + "-" +
		strconv.FormatInt(row.Hero2ID, 10) + "-" +
		strconv.FormatInt(row.Hero3ID, 10)
}

// mergeCandidateByLatest 合并同一支队伍的多条候选。
// 同一秒可能有多场战报，其中部分战法信息为空（0），
// 时间相同时优先保留战法更完整的一条。
func mergeCandidateByLatest(target map[string]PlayerTeam, c playerTeamCandidate) {
	existing, ok := target[c.Key]
	if !ok {
		target[c.Key] = c.Data
		return
	}
	if c.Data.Time > existing.Time {
		target[c.Key] = c.Data
		return
	}
	if c.Data.Time == existing.Time && skillScore(c.Data.AllSkillInfo) > skillScore(existing.AllSkillInfo) {
		target[c.Key] = c.Data
	}
}

// skillScore 统计战法信息里非 0 的战法个数。
func skillScore(info string) int {
	info = strings.TrimSpace(info)
	if info == "" {
		return 0
	}
	n := 0
	for _, part := range strings.Split(info, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		f := strings.Split(part, ",")
		for _, idx := range []int{1, 3, 5} {
			if idx < len(f) {
				v := strings.TrimSpace(f[idx])
				if v != "" && v != "0" {
					n++
				}
			}
		}
	}
	return n
}

// hasFullLineup requires 大营 / 中军 / 前锋 to all be present; 两个武将的残缺队伍
// 不记录。
func hasFullLineup(row PlayerTeam) bool {
	return row.Hero1ID != 0 && row.Hero2ID != 0 && row.Hero3ID != 0
}

// RefreshPlayerTeamCache rebuilds player_team from battle_report, deduped by idu.
func RefreshPlayerTeamCache() error {
	if Conn == nil {
		return nil
	}

	// 1. drop rows that belong to npc battles
	cleanupNPCsSQL := `
		DELETE FROM player_team
		WHERE battle_id IN (
			SELECT battle_id FROM battle_report WHERE npc = 1
		)
	`
	Conn.Exec(cleanupNPCsSQL)

	// 1b. 只有两个武将的残缺队伍不保留
	Conn.Exec("DELETE FROM player_team WHERE hero1_id = 0 OR hero2_id = 0 OR hero3_id = 0")

	// 2. truncate idu at the first comma and force hp to 0
	truncateIduSQL := `
		UPDATE player_team
		SET
			idu = TRIM(CASE WHEN instr(idu, ',') > 0 THEN substr(idu, 1, instr(idu, ',') - 1) ELSE idu END),
			hp = 0
	`
	if err := Conn.Exec(truncateIduSQL).Error; err != nil {
		return err
	}

	// 3. global dedupe by idu, keeping the newest (time DESC, id DESC)
	dedupeSQL := `
		DELETE FROM player_team
		WHERE id NOT IN (
			SELECT id FROM (
				SELECT
					id,
					ROW_NUMBER() OVER (
						PARTITION BY player_name, hero1_id, hero2_id, hero3_id
						ORDER BY time DESC, id DESC
					) as rn
				FROM player_team
				WHERE TRIM(IFNULL(idu, '')) <> ''
			) t
			WHERE rn = 1
		)
	`
	if err := Conn.Exec(dedupeSQL).Error; err != nil {
		return err
	}

	var reports []BattleReport
	if err := Conn.
		Where("(TRIM(IFNULL(attack_idu, '')) <> '' OR TRIM(IFNULL(defend_idu, '')) <> '') AND (npc IS NULL OR npc != 1)").
		Find(&reports).Error; err != nil {
		return err
	}

	candidateByKey := make(map[string]PlayerTeam, len(reports)*2)
	for _, r := range reports {
		if c, ok := makeAttackCandidate(r); ok {
			mergeCandidateByLatest(candidateByKey, c)
		}
		if c, ok := makeDefendCandidate(r); ok {
			mergeCandidateByLatest(candidateByKey, c)
		}
	}

	for _, row := range candidateByKey {
		var existing PlayerTeam
		// match strictly on idu
		err := Conn.
			Where("player_name = ? AND hero1_id = ? AND hero2_id = ? AND hero3_id = ?", row.PlayerName, row.Hero1ID, row.Hero2ID, row.Hero3ID).
			Order("time DESC").
			First(&existing).Error

		if err == nil {
			timeEqualButBetterSkills := row.Time == existing.Time &&
				skillScore(row.AllSkillInfo) > skillScore(existing.AllSkillInfo)
			if row.Time > existing.Time || timeEqualButBetterSkills {
				// never overwrite a full lineup with one that has a missing hero
				if row.Hero1ID == 0 || row.Hero2ID == 0 || row.Hero3ID == 0 {
					continue
				}
				updates := map[string]interface{}{
					"player_name":    row.PlayerName,
					"hero1_id":       row.Hero1ID,
					"hero2_id":       row.Hero2ID,
					"hero3_id":       row.Hero3ID,
					"hero1_level":    row.Hero1Level,
					"hero2_level":    row.Hero2Level,
					"hero3_level":    row.Hero3Level,
					"hero1_star":     row.Hero1Star,
					"hero2_star":     row.Hero2Star,
					"hero3_star":     row.Hero3Star,
					"total_star":     row.TotalStar,
					"hp":             0,
					"hero_type":      row.HeroType,
					"union_name":     row.UnionName,
					"time":           row.Time,
					"battle_id":      row.BattleID,
					"role":           row.Role,
					"all_skill_info": row.AllSkillInfo,
				}
				if updateErr := Conn.Model(&PlayerTeam{}).Where("id = ?", existing.ID).Updates(updates).Error; updateErr != nil {
					return updateErr
				}
			}
			continue
		}

		if createErr := Conn.Create(&row).Error; createErr != nil {
			return createErr
		}
	}

	return nil
}

// CountPlayerTeam reports how many teams the cache currently holds.
func CountPlayerTeam() int64 {
	if Conn == nil {
		return 0
	}
	var n int64
	Conn.Model(&PlayerTeam{}).Count(&n)
	return n
}

// -----------------------------------------------------------------------------
// 同盟战报（reports 表）也参与队伍派生
// -----------------------------------------------------------------------------

// splitPacked splits "a,b;c,d;" into [[a b] [c d]] dropping empty fields.
func splitPacked(input string) [][]string {
	if input == "" {
		return nil
	}
	var out [][]string
	for _, part := range strings.Split(input, ";") {
		if part == "" {
			continue
		}
		var fields []string
		for _, f := range strings.Split(part, ",") {
			if f != "" {
				fields = append(fields, f)
			}
		}
		if len(fields) > 0 {
			out = append(out, fields)
		}
	}
	return out
}

func atoi64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// applyReportHeroInfo fills hero ids/levels/stars from the packed strings that
// 同盟战报 carries instead of separate columns.
func applyReportHeroInfo(row *PlayerTeam, heroInfo, advance string, attack bool) {
	heroes := splitPacked(heroInfo)
	adv := splitPacked(advance)

	var ids [3]int64
	var levels [3]int64
	var stars [3]int64

	for i := 0; i < len(heroes) && i < 3; i++ {
		if len(heroes[i]) >= 2 {
			ids[i] = atoi64(heroes[i][0])
			levels[i] = atoi64(heroes[i][1])
		}
	}

	total := int64(0)
	if attack {
		// 攻方：adv[1..3] 依次对应 1/2/3 号位
		for i := 1; i < len(adv) && i <= 3; i++ {
			if len(adv[i]) > 0 {
				stars[i-1] = atoi64(adv[i][0])
				total += stars[i-1]
			}
		}
	} else {
		// 守方：逆序，adv[0]->3 号位, adv[1]->2 号位, adv[2]->1 号位
		for i := 0; i < len(adv) && i < 3; i++ {
			if len(adv[i]) > 0 {
				pos := 2 - i
				stars[pos] = atoi64(adv[i][0])
				total += stars[pos]
			}
		}
	}

	row.Hero1ID, row.Hero2ID, row.Hero3ID = ids[0], ids[1], ids[2]
	row.Hero1Level, row.Hero2Level, row.Hero3Level = levels[0], levels[1], levels[2]
	row.Hero1Star, row.Hero2Star, row.Hero3Star = stars[0], stars[1], stars[2]
	row.TotalStar = total
	row.Hp = 0
}

// reportTeamID picks the dedupe key for a 同盟战报 side.
//
// battle_report carries "队伍id,成员1,成员2,成员3,0" but 同盟战报 carries
// "0,成员1,成员2,成员3,0" — the leading segment is useless there, so fall back
// to the player name instead of collapsing every report onto idu "0".
func reportTeamID(rawIdu, name string) string {
	idu := normalizeIduPrefix(rawIdu)
	if idu != "" && idu != "0" {
		return idu
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	return "name:" + name
}

// RefreshPlayerTeamFromReports derives player_team rows from the 同盟战报 table
// as well, so 队伍查询 picks up data captured without 详细战报 enabled.
func RefreshPlayerTeamFromReports() error {
	if Conn == nil {
		return nil
	}

	var reports []Report
	if err := Conn.
		Where("(TRIM(IFNULL(attack_idu, '')) <> '' OR TRIM(IFNULL(defend_idu, '')) <> '') AND (npc IS NULL OR npc != 1)").
		Find(&reports).Error; err != nil {
		return err
	}

	cands := make(map[string]PlayerTeam, len(reports)*2)
	for _, r := range reports {
		if idu := reportTeamID(r.AttackIdu, r.AttackName); idu != "" {
			row := PlayerTeam{
				PlayerName:   r.AttackName,
				UnionName:    r.AttackUnionName,
				Idu:          idu,
				Time:         int64(r.Time),
				BattleID:     int64(r.BattleID),
				Role:         "attack",
				AllSkillInfo: r.AllSkillInfo,
				HeroType:     r.AttackHeroType,
			}
			applyReportHeroInfo(&row, r.AttackAllHeroInfo, r.AttackAdvance, true)
			if hasFullLineup(row) {
				mergeCandidateByLatest(cands, playerTeamCandidate{Key: lineupKey(row), Data: row})
			}
		}
		if idu := reportTeamID(r.DefendIdu, r.DefendName); idu != "" {
			row := PlayerTeam{
				PlayerName:   r.DefendName,
				UnionName:    r.DefendUnionName,
				Idu:          idu,
				Time:         int64(r.Time),
				BattleID:     int64(r.BattleID),
				Role:         "defend",
				AllSkillInfo: r.AllSkillInfo,
				HeroType:     r.DefendHeroType,
			}
			applyReportHeroInfo(&row, r.DefendAllHeroInfo, r.DefendAdvance, false)
			if hasFullLineup(row) {
				mergeCandidateByLatest(cands, playerTeamCandidate{Key: lineupKey(row), Data: row})
			}
		}
	}

	for _, row := range cands {
		var existing PlayerTeam
		err := Conn.Where("player_name = ? AND hero1_id = ? AND hero2_id = ? AND hero3_id = ?", row.PlayerName, row.Hero1ID, row.Hero2ID, row.Hero3ID).Order("time DESC").First(&existing).Error
		if err == nil {
			timeEqualButBetterSkills := row.Time == existing.Time &&
				skillScore(row.AllSkillInfo) > skillScore(existing.AllSkillInfo)
			if row.Time > existing.Time || timeEqualButBetterSkills {
				if row.Hero1ID == 0 || row.Hero2ID == 0 || row.Hero3ID == 0 {
					continue
				}
				updates := map[string]interface{}{
					"player_name":    row.PlayerName,
					"hero1_id":       row.Hero1ID,
					"hero2_id":       row.Hero2ID,
					"hero3_id":       row.Hero3ID,
					"hero1_level":    row.Hero1Level,
					"hero2_level":    row.Hero2Level,
					"hero3_level":    row.Hero3Level,
					"hero1_star":     row.Hero1Star,
					"hero2_star":     row.Hero2Star,
					"hero3_star":     row.Hero3Star,
					"total_star":     row.TotalStar,
					"hp":             0,
					"hero_type":      row.HeroType,
					"union_name":     row.UnionName,
					"time":           row.Time,
					"battle_id":      row.BattleID,
					"role":           row.Role,
					"all_skill_info": row.AllSkillInfo,
				}
				if err := Conn.Model(&PlayerTeam{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
					return err
				}
			}
			continue
		}
		if err := Conn.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}
