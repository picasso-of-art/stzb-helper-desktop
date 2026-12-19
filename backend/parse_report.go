package main

// parse_report.go ports parseReport from the original 0.0.3rc2 source.
//
// cmd 92 payload: [[ {report object}, extra... ], ...] — the report itself is
// the first element of each row, unmarshalled straight into model.Report, whose
// primary key is battle_id so repeated pushes upsert instead of duplicating.
//
// 与原版的一处有意差异：原版只保存 `wid == NeededReportPos` 的战报（那是攻城任务
// 的目标地块过滤）。攻城任务页面已按要求删除，这个过滤值恒为 0 会导致一条都不入库，
// 因此这里保存全部解析到的战报。

import (
	"encoding/json"
	"log"
	"strconv"

	"gorm.io/gorm/clause"

	"stzbHelper/model"
)

// parseReportPayload decodes cmd 92 (同盟战报) and stores the reports.
func parseReportPayload(body []byte) {
	log.Println("收到同盟战报消息")

	msgdata := parseZlibData(body)
	if len(msgdata) == 0 {
		log.Println("解析同盟战报失败: 载荷为空")
		return
	}

	var jsondata [][]interface{}
	if err := json.Unmarshal(msgdata, &jsondata); err != nil {
		log.Printf("解析同盟战报 JSON 失败: %v", err)
		logPayloadShape("report", msgdata)
		return
	}

	reports := make([]model.Report, 0, len(jsondata))
	for _, v := range jsondata {
		if len(v) == 0 {
			continue
		}
		raw, err := json.Marshal(v[0])
		if err != nil {
			continue
		}
		var rep model.Report
		if err := json.Unmarshal(raw, &rep); err != nil {
			continue
		}
		if rep.BattleID == 0 {
			continue
		}
		reports = append(reports, rep)
	}

	log.Printf("解析到 %d 条同盟战报", len(reports))
	if len(reports) == 0 {
		return
	}
	if db == nil {
		log.Printf("数据库未打开, 丢弃 %d 条同盟战报", len(reports))
		return
	}

	if err := db.Save(&reports).Error; err != nil {
		log.Println("保存同盟战报失败:", err)
		return
	}
	log.Printf("已保存 %d 条同盟战报", len(reports))

	// 同盟战报同样参与 player_team 派生，保证队伍查询能同步
	if err := model.RefreshPlayerTeamFromReports(); err != nil {
		log.Println("刷新 player_team(同盟战报) 失败:", err)
	} else {
		log.Printf("player_team 已按同盟战报刷新, 当前 %d 支队伍", model.CountPlayerTeam())
	}

	// 同步写入 battle_report：队伍胜率等统计只认这张表
	if err := saveReportsAsBattleReports(reports); err != nil {
		log.Println("同盟战报转存 battle_report 失败:", err)
		return
	}
	if err := model.RefreshPlayerTeamCache(); err != nil {
		log.Println("刷新 player_team(battle_report) 失败:", err)
	}
}

// saveReportsAsBattleReports upserts 同盟战报 into battle_report by battle_id, so
// repeated pushes do not violate the unique index.
func saveReportsAsBattleReports(reports []model.Report) error {
	converted := convertReportsToBattleReports(reports)
	if len(converted) == 0 {
		return nil
	}

	// 与详细战报路径共用同一套内容判重：同一条战报在两种报文里 battle_id 不同，
	// 只按 battle_id upsert 会留下两份。
	kept := make([]model.BattleReport, 0, len(converted))
	for _, br := range converted {
		var sameID int64
		if err := db.Model(&model.BattleReport{}).
			Where("battle_id = ?", br.BattleId).Count(&sameID).Error; err != nil {
			return err
		}
		if sameID == 0 {
			dup, err := isDuplicateBattleContent(br)
			if err != nil {
				return err
			}
			if dup {
				log.Printf("跳过重复同盟战报 battle_id=%d（已存在同内容记录）", br.BattleId)
				continue
			}
		}
		kept = append(kept, br)
	}
	if len(kept) == 0 {
		log.Printf("同盟战报全部与已有记录重复, 未写入 battle_report")
		return nil
	}

	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "battle_id"}},
		UpdateAll: true,
	}).CreateInBatches(&kept, 100).Error; err != nil {
		return err
	}
	log.Printf("已同步 %d 条同盟战报到 battle_report", len(kept))
	return nil
}

// convertReportsToBattleReports maps 同盟战报 rows onto the battle_report table
// so the win-rate queries (which only read battle_report) see them.
func convertReportsToBattleReports(reports []model.Report) []model.BattleReport {
	out := make([]model.BattleReport, 0, len(reports))
	for _, r := range reports {
		if r.BattleID == 0 {
			continue
		}
		br := model.BattleReport{
			BattleId:              int64(r.BattleID),
			Time:                  int64(r.Time),
			Wid:                   strconv.Itoa(r.Wid),
			WidName:               r.WidName,
			AttackName:            r.AttackName,
			AttackUnionName:       r.AttackUnionName,
			AttackClanName:        r.AttackClanName,
			DefendClanName:        r.DefendClanName,
			DefendName:            r.DefendName,
			DefendUnionName:       r.DefendUnionName,
			AttackAdvance:         r.AttackAdvance,
			AttackAllHeroInfo:     r.AttackAllHeroInfo,
			AttackerGearInfo:      r.AttackerGearInfo,
			DefendAdvance:         r.DefendAdvance,
			DefendAllHeroInfo:     r.DefendAllHeroInfo,
			DefenderGearInfo:      r.DefenderGearInfo,
			AttackHeroType:        r.AttackHeroType,
			AttackHeroTypeAdvance: r.AttackHeroTypeAdvance,
			DefendHeroType:        r.DefendHeroType,
			DefendHeroTypeAdvance: r.DefendHeroTypeAdvance,
			AttackHp:              int64(r.AttackHp),
			DefendHp:              int64(r.DefendHp),
			Npc:                   int64(r.Npc),
			AllSkillInfo:          r.AllSkillInfo,
			Result:                int64(r.Result),
			AttackIdu:             r.AttackIdu,
			DefendIdu:             r.DefendIdu,
		}
		out = append(out, parseHeroInfo(br))
	}
	return out
}
