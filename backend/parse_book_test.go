package main

// parse_book_test.go pins the 3686 field mapping against the field positions seen
// in the 主公簿 UI (登录天数、历史最高势力、主城坐标 …)。
//
// 注意：本文件里的玩家名、同盟名、IP、区服 ID 全部是**构造的假数据**，字段位置与真实
// 报文一致，用于回归字段顺序；不包含任何真实玩家信息。

import (
	"testing"
)

func TestParseBookData(t *testing.T) {
	prev := currentProfile
	defer func() { currentProfile = prev }()

	payload := []byte(`[0,{` +
		`"log":{"alliance_id":1000,"liked":318,"role_id":"testrole0001","role_name":"测试玩家#1000001","server":10001,"visted":6795},` +
		`"server":["X0001",74,10001,4],` +
		`"union":[0,"",1000,"示例同盟","新","",0,0,0,0,"",-1,0,1],` +
		`"personal":["测试玩家#1000001","示例昵称",318,11016601,"10000000@10001",10166101,"101693,1794363106",0,2,[],0,"",false,"",29591,0,-1,0,-1,"testrole0001",[],null,0,2384,"示例州","",12888,104,3,1,[],"",36710,[],0,240,"",0,0,"","",8591114],` +
		`"history":[1707,36951945,3131635,40335,27,31,[573558,"吕蒙",100035],87619,0,4],` +
		`"zanAndvistor":[6795,0,[],["示例访客#2000002"]],` +
		`"city_card":["[\"203.0.113.10\",\"000000\",\"中国,某省,某市,某区\"]",0,0,0,0,0,1]` +
		`}]`)

	parseBookDataPayload(payload)

	p := currentProfile
	if p == nil {
		t.Fatal("没有解析出档案")
	}

	want := map[string]interface{}{
		"role_name":       "测试玩家#1000001",
		"role_id":         "testrole0001",
		"server_name":     "X0001",
		"server_id":       10001,
		"alliance_name":   "示例同盟",
		"group_name":      "新",
		"ip":              "203.0.113.10",
		"region":          "中国,某省,某市,某区",
		"power":           29591,
		"main_city":       "859,1114",
		"login_days":      1707,
		"max_kill_season": 36951945,
		"max_wu":          3131635,
		"max_power":       40335,
		"season_count":    27,
		"max_siege":       31,
		"max_demolish":    87619,
		"kill_team_count": 573558,
		"kill_team_hero":  "吕蒙",
		"visitors":        6795,
		"likes":           318,
	}

	for k, expected := range want {
		got := p[k]
		// JSON numbers decode as int via anyToInt, but map[string]interface{}
		// stores them as int already; compare loosely for numeric fields.
		if anyToString(got) != anyToString(expected) {
			t.Errorf("%s: got %v want %v", k, got, expected)
		}
	}
	t.Logf("主城=%v 势力=%v 登录%v天 最高势力=%v 灭敌队伍=%v(%v)",
		p["main_city"], p["power"], p["login_days"], p["max_power"], p["kill_team_hero"], p["kill_team_count"])
}
