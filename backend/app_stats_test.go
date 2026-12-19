package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"stzbHelper/model"
)

// Real-database regression test: opens the user's captured database and checks
// the reconstructed queries return rows in the shape the UI expects.
// Skipped when the sample DB is absent.
// A copy of a real captured database placed next to the sources.
const sampleDB = "1"

func openSample(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(sampleDB + ".db"); err != nil {
		t.Skip("sample database not available")
	}
	d := model.InitDB(sampleDB)
	if d == nil {
		t.Fatal("InitDB returned nil")
	}
	db = d
	dbName = "1"
}

func decode(t *testing.T, raw string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("response is not JSON: %v\n%s", err, raw)
	}
	return m
}

func TestGetPlayerTeam(t *testing.T) {
	openSample(t)

	// player_team is a derived cache: rebuild it from battle_report first, which
	// also exercises the ported RefreshPlayerTeamCache on real data.
	if err := model.RefreshPlayerTeamCache(); err != nil {
		t.Fatalf("RefreshPlayerTeamCache: %v", err)
	}
	t.Logf("player_team 缂撳瓨鏉℃暟: %d", model.CountPlayerTeam())

	m := decode(t, (&App{}).GetPlayerTeam("", "", "", 1, 5))
	if code := int(m["code"].(float64)); code != 200 {
		t.Fatalf("code=%d msg=%v", code, m["msg"])
	}
	data := m["data"].(map[string]interface{})
	list := data["list"].([]interface{})
	total := int(data["total"].(float64))
	t.Logf("total=%d page_rows=%d", total, len(list))
	if total == 0 {
		t.Fatal("expected rows from the sample database")
	}
	if len(list) == 0 || len(list) > 5 {
		t.Fatalf("paging broken: got %d rows for pageSize=5", len(list))
	}
	// 原版行为：兵力恒为 0
	first := list[0].(map[string]interface{})
	if hp := int(first["hp"].(float64)); hp != 0 {
		t.Errorf("hp 应恒为 0 (原版行为), got %d", hp)
	}
	if idu, _ := first["idu"].(string); strings.Contains(idu, ",") {
		t.Errorf("idu 应已截断到第一个逗号前, got %q", idu)
	}
	for _, k := range []string{"player_name", "hero1_id", "hero2_id", "hero3_id", "hero1_level", "time", "role"} {
		if _, ok := first[k]; !ok {
			t.Errorf("missing field %q in PlayerTeam row", k)
		}
	}
	t.Logf("first row: player=%v hero1=%v role=%v", first["player_name"], first["hero1_id"], first["role"])
}

func TestGetTeamWinRateByTeam(t *testing.T) {
	openSample(t)
	m := decode(t, (&App{}).GetTeamWinRateByTeam("", "", "", 1, 5, 15, 10000))
	if code := int(m["code"].(float64)); code != 200 {
		t.Fatalf("code=%d msg=%v", code, m["msg"])
	}
	data := m["data"].(map[string]interface{})
	list := data["list"].([]interface{})
	total := int(data["total"].(float64))
	t.Logf("total=%d page_rows=%d", total, len(list))
	if total == 0 {
		t.Fatal("expected aggregated rows")
	}
	first := list[0].(map[string]interface{})
	for _, k := range []string{"hero1_id", "hero2_id", "hero3_id", "win_count", "loss_count", "total_battles", "win_rate", "players"} {
		if _, ok := first[k]; !ok {
			t.Errorf("missing field %q in TeamWinRateByTeam row", k)
		}
	}
	t.Logf("first: %v/%v/%v battles=%v win=%v rate=%v",
		first["hero1_id"], first["hero2_id"], first["hero3_id"],
		first["total_battles"], first["win_count"], first["win_rate"])
}

func TestGetTeamUserAndGroups(t *testing.T) {
	openSample(t)
	m := decode(t, (&App{}).GetTeamUser())
	if int(m["code"].(float64)) != 200 {
		t.Fatalf("GetTeamUser failed: %v", m["msg"])
	}
	rows := m["data"].([]interface{})
	t.Logf("team_user rows=%d", len(rows))
	if len(rows) == 0 {
		t.Fatal("expected team_user rows")
	}
	first := rows[0].(map[string]interface{})
	for _, k := range []string{"id", "name", "contribute_total", "wu", "group"} {
		if _, ok := first[k]; !ok {
			t.Errorf("missing field %q in TeamUser", k)
		}
	}

	mg := decode(t, (&App{}).GetTeamGroup())
	groups := mg["data"].([]interface{})
	t.Logf("groups=%d %v", len(groups), groups)

	mw := decode(t, (&App{}).GetGroupWu())
	wu := mw["data"].([]interface{})
	t.Logf("group wu rows=%d", len(wu))
	if len(wu) > 0 {
		t.Logf("first group wu: %v", wu[0])
	}
}

// The 5028 鏁版嵁 and 缃戠粶鏁版嵁 pages were removed, so their tests are gone too.

