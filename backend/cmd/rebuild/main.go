// rebuild 是一个离线工具：打开指定数据库并把 player_team 缓存重建一遍。
//
// 用法（在 stzbHelper 目录下）：
//   go run ./cmd/rebuild 1.db
package main

import (
	"fmt"
	"os"

	"stzbHelper/model"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: rebuild <db 名称，不含 .db>")
		os.Exit(1)
	}
	name := os.Args[1]

	db := model.InitDB(name)
	if db == nil {
		fmt.Println("打开数据库失败:", name)
		os.Exit(1)
	}

	var battleMax, teamMax, teamCount int64
	db.Raw("SELECT IFNULL(MAX(time),0) FROM battle_report").Scan(&battleMax)
	db.Raw("SELECT IFNULL(MAX(time),0) FROM player_team").Scan(&teamMax)
	db.Table("player_team").Count(&teamCount)
	fmt.Printf("重建前: 战报最新=%d 队伍最新=%d 队伍数=%d\n", battleMax, teamMax, teamCount)

	if err := model.RefreshPlayerTeamCache(); err != nil {
		fmt.Println("重建失败:", err)
		os.Exit(1)
	}

	db.Table("player_team").Count(&teamCount)
	var valid int64
	db.Table("player_team").Where("hero1_id > 0 AND hero2_id > 0 AND hero3_id > 0").Count(&valid)
	fmt.Printf("重建完成: %d 支队伍（三将齐全 %d 支）\n", teamCount, valid)
}
