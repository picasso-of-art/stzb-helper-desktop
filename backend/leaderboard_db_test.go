package main

// leaderboard_db_test.go: end-to-end check against the real database, ensuring
// every stored row maps to a 州 name (no "region5" or raw numbers leaking out).

import (
	"testing"
)

func TestLeaderboardNamesFromRealDB(t *testing.T) {
	openSample(t)

	m := decode(t, (&App{}).GetLeaderboardData("power"))
	if code := int(m["code"].(float64)); code != 200 {
		t.Fatalf("code=%d msg=%v", code, m["msg"])
	}
	data := m["data"].(map[string]interface{})
	rows := data["rows"].([]interface{})
	if len(rows) == 0 {
		t.Skip("power_rank 还没有数据（在游戏里打开排行榜后重跑）")
	}

	seen := map[int]string{}
	bad := 0
	for _, r := range rows {
		row := r.(map[string]interface{})
		region := int(row["region"].(float64))
		name, _ := row["region_name"].(string)
		seen[region] = name
		if name == "" || name == "region5" {
			bad++
		}
		if len(name) > 0 && name[0] >= '0' && name[0] <= '9' {
			bad++
		}
	}
	t.Logf("共 %d 行, 涉及 %d 个州", len(rows), len(seen))
	for region := 1; region <= 13; region++ {
		if name, ok := seen[region]; ok {
			t.Logf("  州 %d -> %s", region, name)
		}
	}
	if bad > 0 {
		t.Errorf("%d 行的州名没有正确映射", bad)
	}
}
