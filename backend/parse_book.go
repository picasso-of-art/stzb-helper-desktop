package main

// parse_book.go decodes cmd 3686 (主公簿 / 身份包) into a player profile.
//
// The structure was mapped against a real payload:
//
//	log.role_name / role_id / alliance_id / liked / visted
//	server[0]   服务器名      server[2]  服务器 id
//	union[3]    同盟名        union[4]   分组
//	personal[14]  势力值      personal[41] 主城坐标 (8591114 -> 859,1114)
//	history[0]  登录天数      history[1] 最高赛季灭敌   history[2] 历史最高武勋
//	history[3]  历史最高势力  history[4] 赛季参与数     history[5] 最高赛季攻城
//	history[6]  [灭敌数, 武将名, 武将id]                 history[7] 最高赛季拆除
//	zanAndvistor[0] 访客数    log.liked  点赞数
//	city_card[0]  "[\"ip\",\"区划码\",\"国家,省,市,区\"]"
//
// Note: the original 0.0.3rc2 source read role_id from personal[18] and called
// personal[41] "schoolName"; against the real payload role_id is at personal[19]
// and personal[41] is the main-city coordinate, so those are corrected here.

import (
	"time"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"stzbHelper/global"
	"stzbHelper/model"
)

var (
	bookMu         sync.RWMutex
	currentProfile map[string]interface{}
)

// parseBookDataPayload decodes cmd 3686 and stores the player profile.
func parseBookDataPayload(body []byte) {
	text := decodeBody(body)
	dumpBookPayload(text)

	var raw []interface{}
	if err := json.Unmarshal(normalizeRelaxedJSON([]byte(text)), &raw); err != nil {
		log.Printf("[3686] 身份包 JSON 解析失败: %.200s", text)
		return
	}
	if len(raw) < 2 {
		log.Printf("[3686] 身份包长度不足: %d", len(raw))
		return
	}
	root, ok := raw[1].(map[string]interface{})
	if !ok {
		log.Printf("[3686] 身份包 root 结构异常: type=%T", raw[1])
		return
	}

	profile := map[string]interface{}{"updated_at": getTimestamp()}

	// ---- 身份 ----
	if logMap, ok := root["log"].(map[string]interface{}); ok {
		setStr(profile, "role_name", logMap["role_name"])
		setStr(profile, "role_id", logMap["role_id"])
		profile["alliance_id"] = anyToInt(logMap["alliance_id"])
		profile["likes"] = anyToInt(logMap["liked"])
		profile["visitors"] = anyToInt(logMap["visted"])
	}

	// ---- 服务器 / 同盟 ----
	if arr, ok := root["server"].([]interface{}); ok {
		if len(arr) > 0 {
			setStr(profile, "server_name", arr[0])
		}
		if len(arr) > 2 {
			profile["server_id"] = intAt(arr, 2)
		}
	}
	if arr, ok := root["union"].([]interface{}); ok {
		if len(arr) > 3 {
			setStr(profile, "alliance_name", arr[3])
		}
		if len(arr) > 4 {
			setStr(profile, "group_name", arr[4])
		}
	}

	// ---- IP / 地区 ----
	if arr, ok := root["city_card"].([]interface{}); ok && len(arr) > 0 {
		if s, ok := arr[0].(string); ok {
			var cc []string
			if json.Unmarshal([]byte(s), &cc) == nil {
				if len(cc) > 0 {
					profile["ip"] = cc[0]
				}
				if len(cc) > 2 {
					profile["region"] = cc[2]
				}
			}
		}
	}

	// ---- personal ----
	if arr, ok := root["personal"].([]interface{}); ok {
		if len(arr) > 14 {
			profile["power"] = intAt(arr, 14)
		}
		if len(arr) > 28 {
			profile["zhou"] = intAt(arr, 28)
		}
		if len(arr) > 41 {
			wid := intAt(arr, 41)
			profile["main_city"] = formatWid(wid)
			profile["main_city_wid"] = wid
		}
		if anyToString(profile["role_name"]) == "" && len(arr) > 0 {
			setStr(profile, "role_name", arr[0])
		}
		if anyToString(profile["role_id"]) == "" && len(arr) > 19 {
			setStr(profile, "role_id", arr[19])
		}
	}

	// ---- 历史战绩 ----
	if arr, ok := root["history"].([]interface{}); ok {
		profile["login_days"] = intAt(arr, 0)
		profile["max_kill_season"] = intAt(arr, 1)
		profile["max_wu"] = intAt(arr, 2)
		profile["max_power"] = intAt(arr, 3)
		profile["season_count"] = intAt(arr, 4)
		profile["max_siege"] = intAt(arr, 5)
		profile["max_demolish"] = intAt(arr, 7)
		if len(arr) > 6 {
			if team, ok := arr[6].([]interface{}); ok && len(team) >= 3 {
				profile["kill_team_count"] = intAt(team, 0)
				setStr(profile, "kill_team_hero", team[1])
				profile["kill_team_hero_id"] = intAt(team, 2)
			}
		}
	}

	// ---- 访客 ----
	if arr, ok := root["zanAndvistor"].([]interface{}); ok && len(arr) > 0 {
		if n := intAt(arr, 0); n != 0 {
			profile["visitors"] = n
		}
	}

	roleName := anyToString(profile["role_name"])
	roleID := anyToString(profile["role_id"])
	if strings.TrimSpace(roleName) == "" || strings.TrimSpace(roleID) == "" {
		log.Printf("[3686] 身份包缺少关键字段: roleName=%q roleID=%q", roleName, roleID)
		return
	}

	bookMu.Lock()
	currentProfile = profile
	bookMu.Unlock()

	// 原始载荷也留一份，解析出问题时还能补救
	archiveBookPayload(text)

	// 每条主公簿都落库（按 role_id 去重），用于批量采集
	saveBookRecord(profile)

	log.Printf("[3686] 角色身份: %s(%s) 服务器=%s 同盟=%s 势力=%v 登录%v天",
		roleName, roleID, anyToString(profile["server_name"]),
		anyToString(profile["alliance_name"]), profile["power"], profile["login_days"])
}

func setStr(m map[string]interface{}, key string, v interface{}) {
	if s := strings.TrimSpace(anyToString(v)); s != "" {
		m[key] = s
	}
}

// dumpBookPayload keeps the last raw 3686 payload next to the exe, so the field
// layout can be re-checked against the game UI at any time.
func dumpBookPayload(text string) {
	if len(text) < 50 {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "3686_payload.json")
	_ = os.WriteFile(path, []byte(text), 0o644)
}

// GetBookData returns the last parsed 主公簿 profile.
func (a *App) GetBookData() string {
	bookMu.RLock()
	p := currentProfile
	bookMu.RUnlock()

	if p == nil {
		return global.Response{Data: map[string]interface{}{}}.Success()
	}
	out := make(map[string]interface{}, len(p))
	for k, v := range p {
		out[k] = v
	}
	return global.Response{Data: out}.Success()
}


// saveBookRecord 把一条主公簿写入 player_book（同 role_id 只更新）。
func saveBookRecord(profile map[string]interface{}) {
	if db == nil {
		return
	}
	roleID := anyToString(profile["role_id"])
	if roleID == "" {
		return
	}

	row := model.PlayerBook{
		RoleID:       roleID,
		RoleName:     anyToString(profile["role_name"]),
		AllianceName: anyToString(profile["alliance_name"]),
		GroupName:    anyToString(profile["group_name"]),
		ServerName:   anyToString(profile["server_name"]),
		Power:        anyToInt(profile["power"]),
		MainCity:     anyToString(profile["main_city"]),
		MainCityWid:  int64(anyToInt(profile["main_city_wid"])),
		LoginDays:    anyToInt(profile["login_days"]),
		MaxWu:        anyToInt(profile["max_wu"]),
		MaxPower:     anyToInt(profile["max_power"]),
		MaxKill:      anyToInt(profile["max_kill_season"]),
		SeasonCount:  anyToInt(profile["season_count"]),
		Zhou:         anyToInt(profile["zhou"]),
		IP:           anyToString(profile["ip"]),
		Region:       anyToString(profile["region"]),
		UpdatedAt:    time.Now().Unix(),
	}

	var existing model.PlayerBook
	if err := db.Where("role_id = ?", roleID).First(&existing).Error; err == nil {
		e := db.Model(&model.PlayerBook{}).Where("id = ?", existing.Id).Updates(map[string]interface{}{
			"role_name":       row.RoleName,
			"alliance_name":   row.AllianceName,
			"group_name":      row.GroupName,
			"server_name":     row.ServerName,
			"power":           row.Power,
			"main_city":       row.MainCity,
			"main_city_wid":   row.MainCityWid,
			"login_days":      row.LoginDays,
			"max_wu":          row.MaxWu,
			"max_power":       row.MaxPower,
			"max_kill_season": row.MaxKill,
			"season_count":    row.SeasonCount,
			"zhou":            row.Zhou,
			"ip":              row.IP,
			"region":          row.Region,
			"updated_at":      row.UpdatedAt,
		}).Error
		if e != nil {
			log.Println("[主公簿] 更新失败:", e)
		} else {
			log.Printf("[主公簿] 更新 %s(%s) 势力=%d", row.RoleName, row.RoleID, row.Power)
		}
		return
	}

	if e := db.Create(&row).Error; e != nil {
		log.Println("[主公簿] 写入失败:", e)
		return
	}
	var total int64
	db.Model(&model.PlayerBook{}).Count(&total)
	log.Printf("[主公簿] 新增 %s(%s) 势力=%d 同盟=%s 累计 %d 人",
		row.RoleName, row.RoleID, row.Power, row.AllianceName, total)
}

// GetBookRecords 返回采集到的全部主公簿记录。
func (a *App) GetBookRecords() string {
	if db == nil {
		return responseData(map[string]interface{}{"list": []model.PlayerBook{}, "total": 0})
	}
	var rows []model.PlayerBook
	if err := db.Order("updated_at DESC").Find(&rows).Error; err != nil {
		return responseError("查询主公簿失败: " + err.Error())
	}
	return responseData(map[string]interface{}{"list": rows, "total": len(rows)})
}

// ClearBookRecords 清空采集记录。
func (a *App) ClearBookRecords() string {
	if db == nil {
		return responseError("请先选择数据库")
	}
	if err := db.Where("1 = 1").Delete(&model.PlayerBook{}).Error; err != nil {
		return responseError("清空失败: " + err.Error())
	}
	return responseOK("已清空主公簿记录", nil)
}


// archiveBookPayload 把每条主公簿原始载荷追加到 book_dumps.jsonl。
// 一行一条，方便事后用脚本恢复。
func archiveBookPayload(text string) {
	if len(text) < 50 {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	path := filepath.Join(dir, "book_dumps.jsonl")

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()

	line := strings.ReplaceAll(text, "\n", " ")
	line = strings.ReplaceAll(line, "\r", " ")
	_, _ = f.WriteString(line + "\n")
}
