package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"stzbHelper/model"
)

// 验证 xlsx 导出能生成合法文件
func TestExportBookXlsx(t *testing.T) {
	db = model.InitDB(filepath.Join("C:/Users/hai/Desktop", "2"))
	if db == nil {
		t.Fatal("打开数据库失败")
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	raw := (&App{}).ExportBookXlsx()

	var res struct {
		Code int         `json:"code"`
		Msg  string      `json:"msg"`
		Data interface{} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("返回不是 JSON: %s", raw)
	}
	if res.Code != 200 {
		t.Fatalf("导出失败: %s", res.Msg)
	}
	path, _ := res.Data.(string)
	t.Logf("导出成功: %v (%s)", path, res.Msg)

	// 复制到固定位置，方便用 openpyxl 校验，也方便用户直接看
	if path != "" {
		src, err := os.ReadFile(path)
		if err == nil {
			dst := `C:\Users\hai\Desktop\主公簿_测试导出.xlsx`
			if e := os.WriteFile(dst, src, 0o644); e == nil {
				t.Logf("已复制到 %s (%d 字节)", dst, len(src))
			}
		}
	}
}
