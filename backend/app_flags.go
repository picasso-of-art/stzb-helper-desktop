package main

// app_flags.go holds the capture switches exposed on 控制面板.
//
// (任务相关的方法已随「攻城任务」页面一并移除；这两个开关本身是全局采集开关，保留。)

import (
	"log"

	"stzbHelper/global"
	"stzbHelper/model"
)

// Flags driven by the 控制面板 switches. They gate what handlePacket persists
// while packets are being captured.
var (
	getReportEnabled       bool // 获取详细战报
	getBattleReportEnabled bool // 获取攻城战报
	// 主公簿默认开启：批量采集时不用每次手动打开开关
	bookDataEnabled = true
)

// EnableGetReport starts collecting detailed battle reports.
func (a *App) EnableGetReport(taskID int) string {
	getReportEnabled = true
	log.Println("开启获取详细战报")
	names := make([]string, 0, 8)
	if db != nil {
		var roster []model.TeamUser
		if err := db.Select("name").Find(&roster).Error; err == nil {
			for _, u := range roster {
				if u.Name != "" {
					names = append(names, u.Name)
				}
			}
		}
	}
	return global.Response{Message: "已开启", Data: names}.Success()
}

func (a *App) DisableGetReport() string {
	getReportEnabled = false
	log.Println("关闭获取详细战报")
	return global.Response{Message: "已关闭"}.Success()
}

func (a *App) EnableGetBattleReport() string {
	getBattleReportEnabled = true
	log.Println("开启获取攻城战报")
	return global.Response{Message: "已开启"}.Success()
}

func (a *App) DisableGetBattleReport() string {
	getBattleReportEnabled = false
	log.Println("关闭获取攻城战报")
	return global.Response{Message: "已关闭"}.Success()
}

func (a *App) EnableBookData() string {
	bookDataEnabled = true
	log.Println("开启主公簿数据")
	return global.Response{Message: "已开启"}.Success()
}

func (a *App) DisableBookData() string {
	bookDataEnabled = false
	log.Println("关闭主公簿数据")
	return global.Response{Message: "已关闭"}.Success()
}
