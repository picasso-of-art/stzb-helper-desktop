package main

// leaderboard_test.go verifies the cmd 700 parser against a REAL payload
// captured from the live stream (testdata/leaderboard_payload.txt).
//
// The original stores the result in the power_rank table, so the test opens a
// temporary database, runs the parser and reads the rows back.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"stzbHelper/model"
)

// repairTruncatedJSON closes the brackets of a sample cut at the log limit.
func repairTruncatedJSON(t *testing.T, body string) []byte {
	t.Helper()
	var v interface{}
	if err := json.Unmarshal([]byte(body), &v); err == nil {
		return []byte(body)
	}
	idx := len(body)
	for i := 0; i < 400; i++ {
		cut := strings.LastIndex(body[:idx], "}")
		if cut < 0 {
			break
		}
		for _, suffix := range []string{"]]]", "]]", "]", "}]", "}}]"} {
			candidate := body[:cut+1] + suffix
			if json.Unmarshal([]byte(candidate), &v) == nil {
				return []byte(candidate)
			}
		}
		idx = cut
	}
	t.Skip("sample not usable")
	return nil
}

func TestPowerRankFromRealSample(t *testing.T) {
	raw, err := os.ReadFile("testdata/leaderboard_payload.txt")
	if err != nil {
		t.Skip("no captured leaderboard sample")
	}
	payload := repairTruncatedJSON(t, string(raw))

	// temporary database
	prevDB, prevConn := db, model.Conn
	dir := t.TempDir()
	opened := model.InitDB(filepath.Join(dir, "ranktest"))
	if opened == nil {
		t.Skip("cannot open temp database")
	}
	db = opened
	defer func() {
		db, model.Conn = prevDB, prevConn
		if sqlDB, err := opened.DB(); err == nil {
			sqlDB.Close()
		}
	}()

	parsePowerRankPayload(payload)

	rows, err := model.GetPowerRankList(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("解析后 power_rank 为空")
	}

	t.Logf("解析出 %d 条, 前 3 条:", len(rows))
	for i, r := range rows {
		if i >= 3 {
			break
		}
		t.Logf("  #%d %s 势力=%d 州=%d(%s) user_id=%d",
			r.Rank, r.PlayerName, r.PowerValue, r.Region, r.RegionName, r.PlayerID)
	}

	// rank must be 1-based (the payload is 0-based, the port adds 1)
	if rows[0].Rank != 1 {
		t.Errorf("第 1 行名次应为 1, got %d", rows[0].Rank)
	}
	if rows[0].PlayerName == "" || rows[0].PowerValue == 0 {
		t.Errorf("第 1 行缺字段: %+v", rows[0])
	}
	if rows[0].RegionName == "" {
		t.Errorf("州名未映射: %+v", rows[0])
	}

	// 覆盖式更新：再跑一次, 行数不应累加
	before := len(rows)
	parsePowerRankPayload(payload)
	again, _ := model.GetPowerRankList(0)
	if len(again) != before {
		t.Errorf("重复推送应覆盖而非累加: before=%d after=%d", before, len(again))
	}
}

// TestRegionName pins the 州 table: 5..13 come from the original 0.0.4
// frontend, 1..4 complete the 13 regions.
func TestRegionName(t *testing.T) {
	cases := map[int]string{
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
		99: "99",
	}
	for region, want := range cases {
		if got := getRegionName(region); got != want {
			t.Errorf("region %d: got %q want %q", region, got, want)
		}
	}
	// 1..13 必须全部有名字，不能残留数字
	for region := 1; region <= 13; region++ {
		if got := getRegionName(region); got == "" || got[0] >= '0' && got[0] <= '9' {
			t.Errorf("region %d 没有对应州名: %q", region, got)
		}
	}
}

// TestPowerRankEnvelopeShapes covers the player board envelope seen live.
func TestPowerRankEnvelopeShapes(t *testing.T) {
	prevDB, prevConn := db, model.Conn
	dir := t.TempDir()
	opened := model.InitDB(filepath.Join(dir, "ranktest2"))
	if opened == nil {
		t.Skip("cannot open temp database")
	}
	db = opened
	defer func() {
		db, model.Conn = prevDB, prevConn
		if sqlDB, err := opened.DB(); err == nil {
			sqlDB.Close()
		}
	}()

	payload := []byte(`[0,-1,{"name":"我","power":100},300,[[0,{"user_id":7,"name":"甲","power":900,"region":1}],[1,{"user_id":8,"name":"乙","power":800,"region":3}]]]`)
	parsePowerRankPayload(payload)

	rows, _ := model.GetPowerRankList(0)
	if len(rows) != 2 {
		t.Fatalf("rows=%d", len(rows))
	}
	if rows[0].PlayerName != "甲" || rows[0].Rank != 1 || rows[0].RegionName != "司隶" {
		t.Errorf("第 1 行: %+v", rows[0])
	}
	if rows[1].Rank != 2 {
		t.Errorf("第 2 行名次: %d", rows[1].Rank)
	}

	// 无名字或无势力的行按原版规则丢弃
	payload2 := []byte(`[0,-1,null,300,[[0,{"name":"","power":900}],[1,{"name":"丙","power":0}],[2,{"name":"丁","power":50,"region":2}]]]`)
	parsePowerRankPayload(payload2)
	rows, _ = model.GetPowerRankList(0)
	if len(rows) != 1 || rows[0].PlayerName != "丁" {
		t.Errorf("过滤规则不符: %+v", rows)
	}
}
