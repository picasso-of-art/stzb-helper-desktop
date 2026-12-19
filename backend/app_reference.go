package main

// app_reference.go —— 武将 / 战法名字典
//
// 数据库里的 game_reference 表常常是空的，导致界面只能显示 ID。
// 这里把一份字典直接编译进程序，前端一次性拉取后缓存在内存里。

import (
	_ "embed"
	"encoding/json"
	"log"
	"sync"
)

//go:embed refnames.json
var refNamesRaw []byte

type refNames struct {
	Heroes map[string]string `json:"heroes"`
	Skills map[string]string `json:"skills"`
}

var (
	refNamesOnce sync.Once
	refNamesData refNames
)

func loadRefNames() refNames {
	refNamesOnce.Do(func() {
		if err := json.Unmarshal(refNamesRaw, &refNamesData); err != nil {
			log.Println("内置名字典解析失败:", err)
		}
	})
	return refNamesData
}

// GetReferenceNames 返回 {heroes: {id: 名字}, skills: {id: 名字}}
func (a *App) GetReferenceNames() string {
	return responseData(loadRefNames())
}
