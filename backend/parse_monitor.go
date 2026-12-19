package main

// parse_monitor.go fills the battle monitor from the 5028 map push.
//
// The payload is POSITIONAL (object keys are bare numbers, which is why plain
// encoding/json cannot parse it - see normalizeRelaxedJSON):
//
//	[ {playerID: ["name", power, unionID, ...]}, ..., {recordID: [type, playerID, fromWid, toWid, startTime, arriveTime, ...]}, ... ]
//
//	[0] type   [1] player id  [2] from wid  [3] to wid
//	[4] start  [5] arrive     [9] state

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

// unquotedKeyRe matches relaxed JSON where object keys are bare numbers.
var unquotedKeyRe = regexp.MustCompile(`([\[{,]\s*)(\d+)(\s*:)`)

// normalizeRelaxedJSON quotes bare numeric object keys so encoding/json accepts
// the payload. It is a no-op for already valid JSON.
func normalizeRelaxedJSON(data []byte) []byte {
	if !unquotedKeyRe.Match(data) {
		return data
	}
	return unquotedKeyRe.ReplaceAll(data, []byte(`${1}"${2}"${3}`))
}

// monitorPlayer is the player lookup built from the name arrays.
type monitorPlayer struct {
	Name  string
	Union string
}

// parseBattleMonitorPayload walks the 5028 payload and records march candidates.
func parseBattleMonitorPayload(payload []byte) {
	dumpMapPayload(payload)

	var root interface{}
	if err := json.Unmarshal(normalizeRelaxedJSON(payload), &root); err != nil {
		return
	}

	players := map[int]monitorPlayer{}
	marchFound := 0
	byIdu, byName := lookupMonitorTeams()

	// pass 1: player table
	var walkPlayers func(v interface{}, depth int)
	walkPlayers = func(v interface{}, depth int) {
		if depth > 6 {
			return
		}
		switch x := v.(type) {
		case map[string]interface{}:
			for k, val := range x {
				arr, ok := val.([]interface{})
				if !ok || len(arr) < 2 {
					continue
				}
				name, ok := arr[0].(string)
				if !ok || name == "" {
					continue
				}
				id, ok := toInt64(k)
				if !ok {
					continue
				}
				p := monitorPlayer{Name: name}
				for _, item := range arr {
					if sub, ok := item.([]interface{}); ok && len(sub) >= 3 {
						if s, ok := sub[2].(string); ok && s != "" {
							p.Union = s
						}
					}
				}
				players[int(id)] = p
			}
			for _, vv := range x {
				walkPlayers(vv, depth+1)
			}
		case []interface{}:
			for _, vv := range x {
				walkPlayers(vv, depth+1)
			}
		}
	}
	walkPlayers(root, 0)

	// pass 2: march records
	var walkMarch func(v interface{}, depth int)
	walkMarch = func(v interface{}, depth int) {
		if depth > 6 || marchFound > 500 {
			return
		}
		switch x := v.(type) {
		case map[string]interface{}:
			for k, val := range x {
				arr, ok := val.([]interface{})
				if !ok || len(arr) < 6 {
					continue
				}
				// the first six elements must be numeric
				nums := make([]int64, 0, 6)
				numeric := true
				for i := 0; i < 6; i++ {
					n, ok := toInt64(arr[i])
					if !ok {
						numeric = false
						break
					}
					nums = append(nums, n)
				}
				if !numeric {
					continue
				}

				state := int64(-1)
				if len(arr) > 9 {
					if n, ok := toInt64(arr[9]); ok {
						state = n
					}
				}

				fromWid, toWid := int(nums[2]), int(nums[3])
				arriveTime := nums[5]
				if toWid <= 0 || arriveTime <= 0 {
					continue
				}

				playerID := int(nums[1])
				rec := BattleMonitorRecord{
					CmdID:         5028,
					Ts:            getTimestamp(),
					ReceivedAt:    getTimestamp(),
					MainID:        k,
					PlayerID:      playerID,
					Wid:           fromWid,
					WidText:       formatWid(fromWid),
					TargetWid:     toWid,
					TargetWidText: formatWid(toWid),
					ArriveTime:    arriveTime,
					RecordType:    "march",
					Parsed:        true,
					ParseStatus:   "已解析",
				}
				if p, ok := players[playerID]; ok {
					rec.AttackerName = p.Name
					rec.AttackUnionName = p.Union
				}

				// state: keep the raw value from index 9
				if state >= 0 {
					rec.MarchState = int(state)
				} else if arriveTime > getTimestamp()/1000 {
					rec.MarchState = 0
				} else {
					rec.MarchState = 1
				}

				// team matching: try every number against player_team.idu first,
				// then fall back to the player name
				matched := false
				for _, n := range nums {
					if n <= 0 {
						continue
					}
					if t, ok := byIdu[strconv.FormatInt(n, 10)]; ok {
						rec.Result = t.Label
						rec.ResultText = t.Label
						matched = true
						break
					}
				}
				if !matched && rec.AttackerName != "" {
					if t, ok := byName[rec.AttackerName]; ok {
						rec.Result = t.Label
						rec.ResultText = t.Label
						matched = true
					}
				}
				if !matched {
					rec.Result = "数据库暂无该队伍"
					rec.ResultText = "数据库暂无该队伍"
				}

				raw, _ := json.Marshal(x)
				rec.RawSize = len(raw)
				if len(raw) > 200 {
					raw = raw[:200]
				}
				rec.RawPreview = string(raw)

				addBattleMonitorRecord(rec)
				marchFound++
			}
			for _, vv := range x {
				walkMarch(vv, depth+1)
			}
		case []interface{}:
			for _, vv := range x {
				walkMarch(vv, depth+1)
			}
		}
	}
	walkMarch(root, 0)

	if marchFound > 0 {
		log.Printf("战场监控: 从 5028 解析到 %d 条行军", marchFound)
	}
}

// dumpMapPayload keeps the most recent 5028 payload next to the exe so the raw
// structure (including every id in it) can be inspected at any time.
func dumpMapPayload(payload []byte) {
	// small heartbeat frames would otherwise overwrite the interesting ones
	if len(payload) < 400 {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "5028_payload.json")
	_ = os.WriteFile(path, payload, 0o644)
}

// formatWid renders a tile id as x,y.
func formatWid(wid int) string {
	if wid <= 0 {
		return ""
	}
	return fmt.Sprintf("%d,%d", wid/10000, wid%10000)
}
