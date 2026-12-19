package main

// parse_battledata.go ports parseBattleData / parseHeroInfo / splitAndFilter from
// the original 0.0.3rc2 source.
//
// cmd 92 payload (when 获取详细战报 is on): [[ {battle object}, ... ], ...]
// Each battle object is stored in battle_report (battle_id is unique), then the
// player_team cache is rebuilt from battle_report.

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"gorm.io/gorm/clause"

	"stzbHelper/model"
)

// isDuplicateBattleContent 判断库里是否已有同内容的战报。
//
// 判重不能只看 battle_id：同盟战报与详细战报对同一场战斗给出的 battle_id
// 并不相同，只有比较时间、地块、双方、血量、结果和助攻 ID 才能识别出来。
func isDuplicateBattleContent(br model.BattleReport) (bool, error) {
	var n int64
	err := db.Model(&model.BattleReport{}).
		Where("time = ? AND wid = ? AND attack_name = ? AND defend_name = ? "+
			"AND attack_hp = ? AND defend_hp = ? AND result = ? "+
			"AND COALESCE(attack_help_id, '') = ?",
			br.Time, br.Wid, br.AttackName, br.DefendName,
			br.AttackHp, br.DefendHp, br.Result, br.AttackHelpId).
		Count(&n).Error
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// battleData is the intermediate decoded battle object (Wid may be a number or
// a string, hence interface{}).
type battleData struct {
	BattleId              int64       `json:"battle_id"`
	AttackHelpId          string      `json:"attack_help_id"`
	Time                  int64       `json:"time"`
	Wid                   interface{} `json:"wid"`
	WidName               string      `json:"wid_name"`
	AttackName            string      `json:"attack_name"`
	AttackUnionName       string      `json:"attack_union_name"`
	AttackClanName        string      `json:"attack_clan_name"`
	DefendClanName        string      `json:"defend_clan_name"`
	DefendName            string      `json:"defend_name"`
	DefendUnionName       string      `json:"defend_union_name"`
	AttackAdvance         string      `json:"attack_advance"`
	AttackAllHeroInfo     string      `json:"attack_all_hero_info"`
	AttackerGearInfo      string      `json:"attacker_gear_info"`
	DefendAdvance         string      `json:"defend_advance"`
	DefendAllHeroInfo     string      `json:"defend_all_hero_info"`
	DefenderGearInfo      string      `json:"defender_gear_info"`
	AttackHeroType        string      `json:"attack_hero_type"`
	AttackHeroTypeAdvance string      `json:"attack_hero_type_advance"`
	DefendHeroType        string      `json:"defend_hero_type"`
	DefendHeroTypeAdvance string      `json:"defend_hero_type_advance"`
	AttackHp              int64       `json:"attack_hp"`
	DefendHp              int64       `json:"defend_hp"`
	Npc                   int64       `json:"npc"`
	AllSkillInfo          string      `json:"all_skill_info"`
	Result                int64       `json:"result"`
	AttackIdu             string      `json:"attack_idu"`
	DefendIdu             string      `json:"defend_idu"`
}

// parseBattleDataPayload decodes cmd 92 (详细战报) and stores the battles.
func parseBattleDataPayload(body []byte) {
	msgdata := parseZlibData(body)
	if len(msgdata) == 0 {
		log.Println("解析详细战报失败: 载荷为空")
		return
	}

	var rawData []interface{}
	if err := json.Unmarshal(msgdata, &rawData); err != nil {
		log.Printf("解析详细战报 JSON 失败: %v", err)
		logPayloadShape("battledata", msgdata)
		return
	}

	battleCount := 0
	for _, item := range rawData {
		battleArray, ok := item.([]interface{})
		if !ok || len(battleArray) == 0 {
			continue
		}
		battleMap, ok := battleArray[0].(map[string]interface{})
		if !ok {
			continue
		}

		jsonData, err := json.Marshal(battleMap)
		if err != nil {
			continue
		}
		var bd battleData
		if err := json.Unmarshal(jsonData, &bd); err != nil {
			continue
		}

		// wid may arrive as string or number
		widStr := ""
		switch v := bd.Wid.(type) {
		case string:
			widStr = v
		case float64:
			widStr = strconv.FormatInt(int64(v), 10)
		case int64:
			widStr = strconv.FormatInt(v, 10)
		case int:
			widStr = strconv.Itoa(v)
		default:
			widStr = fmt.Sprintf("%v", v)
		}

		attackIdu := bd.AttackIdu
		if comma := strings.Index(attackIdu, ","); comma >= 0 {
			attackIdu = attackIdu[:comma]
		}
		defendIdu := bd.DefendIdu
		if comma := strings.Index(defendIdu, ","); comma >= 0 {
			defendIdu = defendIdu[:comma]
		}

		report := model.BattleReport{
			BattleId:              bd.BattleId,
			AttackHelpId:          bd.AttackHelpId,
			Time:                  bd.Time,
			Wid:                   widStr,
			WidName:               bd.WidName,
			AttackName:            bd.AttackName,
			AttackUnionName:       bd.AttackUnionName,
			AttackClanName:        bd.AttackClanName,
			DefendClanName:        bd.DefendClanName,
			DefendName:            bd.DefendName,
			DefendUnionName:       bd.DefendUnionName,
			AttackAdvance:         bd.AttackAdvance,
			AttackAllHeroInfo:     bd.AttackAllHeroInfo,
			AttackerGearInfo:      bd.AttackerGearInfo,
			DefendAdvance:         bd.DefendAdvance,
			DefendAllHeroInfo:     bd.DefendAllHeroInfo,
			DefenderGearInfo:      bd.DefenderGearInfo,
			AttackHeroType:        bd.AttackHeroType,
			AttackHeroTypeAdvance: bd.AttackHeroTypeAdvance,
			DefendHeroType:        bd.DefendHeroType,
			DefendHeroTypeAdvance: bd.DefendHeroTypeAdvance,
			AttackHp:              bd.AttackHp,
			DefendHp:              bd.DefendHp,
			Npc:                   bd.Npc,
			AllSkillInfo:          bd.AllSkillInfo,
			Result:                bd.Result,
			AttackIdu:             attackIdu,
			DefendIdu:             defendIdu,
		}

		report = parseHeroInfo(report)
		if db == nil {
			break
		}

		// 同一场战斗可能同时出现在「同盟战报」和「详细战报」两种报文里，
		// 两次携带的 battle_id 不同（通常相差 1），只靠 battle_id 唯一索引
		// 拦不住，于是列表里会出现「15 条中夹着 1 条重复」。
		// 这里在 battle_id 未出现过时，再按内容判一次重。
		var sameID int64
		if err := db.Model(&model.BattleReport{}).
			Where("battle_id = ?", report.BattleId).Count(&sameID).Error; err != nil {
			log.Printf("查询战报是否存在失败: %v", err)
		}
		if sameID == 0 {
			if dup, err := isDuplicateBattleContent(report); err != nil {
				log.Printf("战报内容查重失败: %v", err)
			} else if dup {
				log.Printf("跳过重复战报 battle_id=%d（已存在同内容记录）", report.BattleId)
				continue
			}
		}

		// battle_id 已存在时直接更新，避免 INSERT 撞唯一索引（原来的 2067 错误）
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "battle_id"}},
			UpdateAll: true,
		}).Create(&report).Error; err != nil {
			log.Printf("保存战斗报告失败: %v", err)
			continue
		}
		battleCount++
	}

	log.Printf("详细战报已保存: %d 条", battleCount)
	if battleCount > 0 {
		if err := model.RefreshPlayerTeamCache(); err != nil {
			log.Printf("刷新 player_team 缓存失败: %v", err)
		}
	}
}

// parseHeroInfo fills hero ids / levels / stars from the packed strings.
func parseHeroInfo(report model.BattleReport) model.BattleReport {
	attackAdvance := splitAndFilter(report.AttackAdvance, ";")

	attackTotal := int64(0)
	for i, advance := range attackAdvance {
		if i == 0 {
			continue
		}
		if len(advance) > 0 {
			star, err := strconv.ParseInt(advance[0], 10, 64)
			if err == nil {
				switch i {
				case 1:
					report.AttackHero1Star = star
				case 2:
					report.AttackHero2Star = star
				case 3:
					report.AttackHero3Star = star
				}
				attackTotal += star
			}
		}
	}
	report.AttackTotalStar = attackTotal

	defendAdvance := splitAndFilter(report.DefendAdvance, ";")

	defendTotal := int64(0)
	for i, advance := range defendAdvance {
		if i == 3 {
			continue
		}
		if len(advance) > 0 {
			star, err := strconv.ParseInt(advance[0], 10, 64)
			if err == nil {
				switch i {
				case 0:
					report.DefendHero3Star = star
				case 1:
					report.DefendHero2Star = star
				case 2:
					report.DefendHero1Star = star
				}
				defendTotal += star
			}
		}
	}
	report.DefendTotalStar = defendTotal

	attackHeroInfo := splitAndFilter(report.AttackAllHeroInfo, ";")
	for i, hero := range attackHeroInfo {
		if len(hero) >= 2 {
			heroID, _ := strconv.ParseInt(hero[0], 10, 64)
			heroLevel, _ := strconv.ParseInt(hero[1], 10, 64)
			switch i {
			case 0:
				report.AttackHero1Id = heroID
				report.AttackHero1Level = heroLevel
			case 1:
				report.AttackHero2Id = heroID
				report.AttackHero2Level = heroLevel
			case 2:
				report.AttackHero3Id = heroID
				report.AttackHero3Level = heroLevel
			}
		}
	}

	defendHeroInfo := splitAndFilter(report.DefendAllHeroInfo, ";")
	for i, hero := range defendHeroInfo {
		if len(hero) >= 2 {
			heroID, _ := strconv.ParseInt(hero[0], 10, 64)
			heroLevel, _ := strconv.ParseInt(hero[1], 10, 64)
			switch i {
			case 0:
				report.DefendHero1Id = heroID
				report.DefendHero1Level = heroLevel
			case 1:
				report.DefendHero2Id = heroID
				report.DefendHero2Level = heroLevel
			case 2:
				report.DefendHero3Id = heroID
				report.DefendHero3Level = heroLevel
			}
		}
	}

	return report
}

// splitAndFilter splits "a,b;c,d" into [[a b] [c d]] dropping empty fields.
func splitAndFilter(input string, delimiter string) [][]string {
	if input == "" {
		return [][]string{}
	}

	parts := strings.Split(input, delimiter)
	var result [][]string

	for _, part := range parts {
		if part != "" {
			subParts := strings.Split(part, ",")
			var filtered []string
			for _, subPart := range subParts {
				if subPart != "" {
					filtered = append(filtered, subPart)
				}
			}
			if len(filtered) > 0 {
				result = append(result, filtered)
			}
		}
	}

	return result
}
