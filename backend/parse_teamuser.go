package main

// parse_teamuser.go ports parseTeamUser from the original 0.0.3rc2 source.
//
// The payload is a JSON array of arrays, one row per alliance member with at
// least 31 columns:
//
//	[0]  id            [1]  名称        [2]  总贡献
//	[6]  坐标          [7]  本周贡献    [8]  势力
//	[10] 武勋          [13] 分组        [30] 加入时间
//
// After saving the rows the original deletes every row whose id is not in the
// payload, so the table always mirrors the alliance roster.

import (
	"encoding/json"
	"log"

	"stzbHelper/model"
)

// parseTeamUserPayload decodes cmd 103 and replaces the team_user table.
func parseTeamUserPayload(payload []byte) {
	msgdata := payload
	if d := parseZlibData(payload); len(d) > 0 && string(d) != string(payload) {
		// still zlib wrapped (type 2/3 body was passed straight in)
		msgdata = d
	}

	var rows [][]interface{}
	if err := json.Unmarshal(msgdata, &rows); err != nil || len(rows) == 0 {
		logPayloadShape("teamuser", payload)
		return
	}

	users := make([]model.TeamUser, 0, len(rows))
	ids := make([]int, 0, len(rows))
	for _, item := range rows {
		u := toTeamUser(item)
		if u.Id == 0 {
			continue
		}
		users = append(users, u)
		ids = append(ids, u.Id)
	}

	if len(users) == 0 {
		log.Printf("同盟成员解析: 收到 %d 行, 但没有有效行 (首行长度 %d)", len(rows), len(rows[0]))
		return
	}

	if db == nil {
		log.Printf("同盟成员解析: 数据库未打开, 丢弃 %d 行", len(users))
		return
	}

	if err := db.Save(&users).Error; err != nil {
		log.Println("同盟成员写入失败:", err)
		return
	}
	// everyone who left the alliance disappears from the table
	if err := db.Not("id", ids).Delete(&model.TeamUser{}).Error; err != nil {
		log.Println("同盟成员清理旧记录失败:", err)
	}

	log.Printf("同盟成员已同步: %d 人 (收到 %d 行)", len(users), len(rows))

	// 原版在同盟成员更新后刷新分组武勋周快照
	if err := model.RefreshGroupWuStats(); err != nil {
		log.Println("刷新分组武勋统计失败:", err)
	}
}

// toTeamUser maps one payload row, mirroring model.ToTeamUser.
func toTeamUser(data []interface{}) model.TeamUser {
	if len(data) < 31 {
		return model.TeamUser{}
	}

	group := anyToString(data[13])
	if group == "" {
		group = "未分组"
	}

	return model.TeamUser{
		Id:              intAt(data, 0),
		Name:            stringAt(data, 1),
		ContributeTotal: intAt(data, 2),
		ContributeWeek:  intAt(data, 7),
		Pos:             intAt(data, 6),
		Power:           intAt(data, 8),
		Wu:              intAt(data, 10),
		Group:           group,
		JoinTime:        intAt(data, 30),
	}
}
