package main

import (
	"path/filepath"
	"testing"

	"stzbHelper/model"
)

// 验证主公簿落库：首次新增、同一 role_id 再写应更新而不是重复插入。
func TestSaveBookRecord(t *testing.T) {
	dir := t.TempDir()
	db = model.InitDB(filepath.Join(dir, "booktest"))
	if db == nil {
		t.Fatal("数据库初始化失败")
	}

	profile := map[string]interface{}{
		"role_id":       "10086",
		"role_name":     "测试玩家",
		"alliance_name": "测试同盟",
		"group_name":    "一组",
		"server_name":   "S1",
		"power":         123456,
		"main_city":     "859,1114",
		"login_days":    321,
		"max_wu":        987654,
		"ip":            "203.0.113.10",
		"region":        "中国,广东省,深圳市",
	}

	saveBookRecord(profile)

	var rows []model.PlayerBook
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("期望 1 条，实际 %d 条", len(rows))
	}
	r := rows[0]
	if r.RoleName != "测试玩家" || r.AllianceName != "测试同盟" || r.Power != 123456 || r.LoginDays != 321 {
		t.Fatalf("字段不对: %+v", r)
	}

	// 再写一次同样的 role_id，只更新势力
	profile["power"] = 200000
	saveBookRecord(profile)

	rows = nil
	db.Find(&rows)
	if len(rows) != 1 {
		t.Fatalf("重复写入应更新，实际 %d 条", len(rows))
	}
	if rows[0].Power != 200000 {
		t.Fatalf("更新失败，势力=%d", rows[0].Power)
	}

	// 另一个玩家应新增
	profile2 := map[string]interface{}{"role_id": "20000", "role_name": "第二个人", "power": 1}
	saveBookRecord(profile2)

	var total int64
	db.Model(&model.PlayerBook{}).Count(&total)
	if total != 2 {
		t.Fatalf("期望共 2 条，实际 %d 条", total)
	}
	// 关闭底层连接，否则 t.TempDir 清理时会报文件占用
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}

	t.Logf("通过：写入/更新/去重都正常，共 %d 条", total)
}
