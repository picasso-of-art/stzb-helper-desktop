package main

// parse_rank.go ports parsePowerRankData / parsePowerRankFromMap / getRegionName
// from the original 0.0.3rc2 source.
//
// cmd 700 payload shape:
//
//	[0] 0            [1] 本排名次 (-1 = 未上榜)
//	[2] 本人信息     [3] 300
//	[4] [[排名, {user_id,name,power,region,...}], ...]   ← 排名是 0 基
//
// The result goes into the power_rank table, replacing the previous snapshot.

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"stzbHelper/model"
)

// dumpRankPayload 把排行榜原始载荷写到 exe 同目录，用于核对字段。
func dumpRankPayload(msgdata []byte) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "700_payload.json")
	_ = os.WriteFile(path, msgdata, 0o644)
}

// parsePowerRankPayload decodes cmd 700 and refreshes the power_rank table.
func parsePowerRankPayload(body []byte) {
	log.Println("收到势力值排行榜消息(700协议)")

	msgdata := parseZlibData(body)
	if len(msgdata) == 0 {
		log.Println("解析势力值排行榜失败: 载荷为空")
		return
	}

	// 转储原始载荷，便于核对字段（是否包含坐标等）
	dumpRankPayload(msgdata)

	var rawData []interface{}
	if err := json.Unmarshal(msgdata, &rawData); err != nil {
		log.Printf("解析势力值排行榜 JSON 失败: %v", err)
		logPayloadShape("leaderboard", msgdata)
		return
	}

	// rawData[0]=0  rawData[1]=本人排名  rawData[2]=本人信息  rawData[3]=300  rawData[4]=榜单
	if len(rawData) < 5 {
		log.Printf("势力值排行榜载荷格式不符: 长度 %d", len(rawData))
		return
	}

	rankArray, ok := rawData[4].([]interface{})
	if !ok {
		log.Printf("势力值排行榜 rawData[4] 不是数组, type=%T", rawData[4])
		return
	}

	powerRanks := make([]model.PowerRank, 0, len(rankArray))
	for idx, rankItem := range rankArray {
		itemArray, ok := rankItem.([]interface{})
		if !ok || len(itemArray) < 2 {
			continue
		}

		// 排名从 0 开始，+1 后才是显示名次
		rankNum := intAt(itemArray, 0)

		playerInfo, ok := itemArray[1].(map[string]interface{})
		if !ok {
			if idx < 3 {
				log.Printf("势力值排行榜第 %d 项玩家信息不是 map, type=%T", idx, itemArray[1])
			}
			continue
		}

		if r := parsePowerRankFromMap(playerInfo); r != nil {
			r.Rank = rankNum + 1
			powerRanks = append(powerRanks, *r)
		}
	}

	if len(powerRanks) == 0 {
		log.Println("未解析到有效的势力值排行榜数据")
		return
	}

	if err := model.SavePowerRank(powerRanks); err != nil {
		log.Printf("保存势力值排行榜失败: %v", err)
		return
	}
	log.Printf("成功保存 %d 条势力值排行榜数据", len(powerRanks))
}

// parsePowerRankFromMap extracts one row; nil when the entry is unusable.
func parsePowerRankFromMap(data map[string]interface{}) *model.PowerRank {
	rank := &model.PowerRank{}

	rank.PlayerID = int64(anyToInt(data["user_id"]))
	rank.PlayerName = anyToString(data["name"])
	rank.PowerValue = int64(anyToInt(data["power"]))

	if region, ok := toInt64(data["region"]); ok {
		rank.Region = int(region)
		rank.RegionName = getRegionName(int(region))
	}

	// the original rejects rows without a name or a power value
	if rank.PlayerName == "" || rank.PowerValue == 0 {
		return nil
	}
	return rank
}

// toInt64 mirrors the original helper: numbers, and numeric strings.
func toInt64(v interface{}) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case float32:
		return int64(x), true
	case int:
		return int64(x), true
	case int64:
		return x, true
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	}
	return 0, false
}

// getRegionName maps a region id to its 州 name.
//
// 5..13 are taken verbatim from the original 0.0.4 frontend bundle
// ({5:冀州,6:青州,7:徐州,8:扬州,9:并州,10:凉州,11:益州,12:幽州,13:荆州}).
// The original never defines 1..4, so they are completed here with the remaining
// 州 (司隶/兖州/豫州/雍州).
func getRegionName(region int) string {
	regionMap := map[int]string{
		1:  "司隶",
		2:  "兖州",
		3:  "豫州",
		4:  "雍州",
		5:  "冀州",
		6:  "青州",
		7:  "徐州",
		8:  "扬州",
		9:  "并州",
		10: "凉州",
		11: "益州",
		12: "幽州",
		13: "荆州",
	}
	if name, ok := regionMap[region]; ok {
		return name
	}
	return strconv.Itoa(region)
}
