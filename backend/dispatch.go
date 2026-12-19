package main

// dispatch.go routes one decoded frame to the parser that belongs to its cmd id.

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// decodeJSONPayload tries to interpret a payload as JSON.
func decodeJSONPayload(data []byte) (interface{}, bool) {
	s := strings.TrimSpace(string(data))
	if s == "" || (s[0] != '[' && s[0] != '{') {
		return nil, false
	}
	var v interface{}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return nil, false
	}
	return v, true
}

// formatPacketPayload renders a payload for display: JSON is pretty printed,
// anything else is shown as hex.
func formatPacketPayload(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	if v, ok := decodeJSONPayload(data); ok {
		if b, err := json.MarshalIndent(v, "", "  "); err == nil {
			return string(b)
		}
	}
	return fmt.Sprintf("% x", data)
}

// ParseData is the dispatch entry point, mirroring the original ParseData:
// the cmd id decides the parser, and every parser receives the raw body exactly
// as the original passed it. text is the already decoded payload (decoding it
// twice would produce different results for partial zlib streams).
func ParseData(cmdID int, body []byte, text, src, dst string) {
	payload := []byte(text)

	switch cmdID {
	case 103:
		// 同盟成员 — receives the raw body like the original parseTeamUser
		parseTeamUserPayload(body)
	case 92:
		if getReportEnabled {
			log.Println("已开启获取详细战报，当前解析详细战报")
			parseBattleDataPayload(body)
		} else {
			// 原版同样把原始 body 交给 parseReport
			parseReportPayload(body)
		}
	case 5028:
		// 地图场景推送：战场实时监控从这里取行军数据
		parsePlayerTeamPayload(cmdID, payload)
		if len(payload) > 0 {
			parseBattleMonitorPayload(payload)
		}
	case 3686:
		// 主公簿：既携带玩家队伍，也携带角色身份档案
		parsePlayerTeamPayload(cmdID, payload)
		parseBookDataPayload(body)
	case 700:
		// 势力值排行榜 — 原版同样把原始 body 交给 parsePowerRankData
		parsePowerRankPayload(body)
	case 724, 711, 2100:
		// 聊天窗口页面已按要求删除，这里只保留分发位置
	case 5026:
		if decompressed := parseZlibData(body); len(decompressed) > 0 {
			parseBuildingPayload(cmdID, decompressed)
		}
	}
}

// -----------------------------------------------------------------------------
// payload containers
// -----------------------------------------------------------------------------

// payloadNode walks loosely typed JSON: the game sends positional arrays whose
// meaning depends on the cmd, so the parsers index into them defensively.
func payloadNode(v interface{}) []interface{} {
	if arr, ok := v.([]interface{}); ok {
		return arr
	}
	return nil
}

func at(arr []interface{}, i int) interface{} {
	if i < 0 || i >= len(arr) {
		return nil
	}
	return arr[i]
}

func stringAt(arr []interface{}, i int) string {
	return anyToString(at(arr, i))
}

func intAt(arr []interface{}, i int) int {
	return anyToInt(at(arr, i))
}

// logUnknownCmd records the first occurrence of every unrecognised cmd id.
var loggedUnknownCmds = map[int]bool{}

func logUnknownCmd(cmd int, payload []byte) {
	if loggedUnknownCmds[cmd] {
		return
	}
	loggedUnknownCmds[cmd] = true
	head := payload
	if len(head) > 120 {
		head = head[:120]
	}
	log.Printf("未处理的 cmd=%d payload=%q", cmd, string(head))
}
