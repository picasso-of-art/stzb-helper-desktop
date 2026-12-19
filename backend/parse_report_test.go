package main

// parse_report_test.go checks the cmd 92 parser against a temp database.

import (
	"path/filepath"
	"testing"

	"stzbHelper/model"
)

func TestParseReportPayload(t *testing.T) {
	prevDB, prevConn := db, model.Conn
	opened := model.InitDB(filepath.Join(t.TempDir(), "reporttest"))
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

	payload := []byte(`[[{"battle_id":1001,"wid":9481281,"attack_name":"甲","defend_name":"乙","time":1793878348}],` +
		`[{"battle_id":1002,"wid":9481282,"attack_name":"丙","defend_name":"丁","time":1793878349}]]`)
	parseReportPayload(payload)

	var n int64
	opened.Model(&model.Report{}).Count(&n)
	if n != 2 {
		t.Fatalf("应写入 2 条战报, 实际 %d", n)
	}

	// 重复推送同一批：battle_id 是主键，应当 upsert 而不是重复插入
	parseReportPayload(payload)
	opened.Model(&model.Report{}).Count(&n)
	if n != 2 {
		t.Errorf("重复推送后应仍为 2 条, 实际 %d", n)
	}

	// 非 JSON 载荷只记录形状，不应 panic
	parseReportPayload([]byte{0x03, 0x01, 0x02})
}
