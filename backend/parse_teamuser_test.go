package main

import (
	"encoding/json"
	"testing"

	"stzbHelper/model"
)

// memberRow builds a 31 column alliance member row as the game sends it.
func memberRow(id int, name string, group string) []interface{} {
	row := make([]interface{}, 31)
	row[0] = float64(id)
	row[1] = name
	row[2] = float64(12345) // 总贡献
	row[6] = float64(9481281) // 坐标
	row[7] = float64(678)    // 本周贡献
	row[8] = float64(29591)  // 势力
	row[10] = float64(4321)  // 武勋
	row[13] = group
	row[30] = float64(1793878348) // 加入时间
	return row
}

// TestToTeamUser checks the column mapping against the original model.ToTeamUser.
func TestToTeamUser(t *testing.T) {
	row := memberRow(13848, "示例成员", "示例分组")
	u := toTeamUser(row)

	want := model.TeamUser{
		Id:              13848,
		Name:            "示例成员",
		ContributeTotal: 12345,
		ContributeWeek:  678,
		Pos:             9481281,
		Power:           29591,
		Wu:              4321,
		Group:           "示例分组",
		JoinTime:        1793878348,
	}
	if u != want {
		t.Fatalf("mapping mismatch:\n got=%+v\nwant=%+v", u, want)
	}

	// empty group becomes 未分组, exactly like the original
	if g := toTeamUser(memberRow(1, "甲", "")).Group; g != "未分组" {
		t.Errorf("空分组应转为 未分组, got %q", g)
	}

	// rows shorter than 31 columns are rejected
	if u := toTeamUser(make([]interface{}, 30)); u.Id != 0 {
		t.Errorf("短行应被拒绝, got %+v", u)
	}
}

// TestParseTeamUserPayload feeds a realistic payload through the parser with no
// database attached; it must not panic and must parse every row.
func TestParseTeamUserPayload(t *testing.T) {
	rows := [][]interface{}{
		memberRow(1, "甲", "示例分组"),
		memberRow(2, "乙", ""),
		memberRow(3, "丙", "破阵"),
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}

	saved := db
	db = nil
	defer func() { db = saved }()

	// no db: logs and returns, but must not panic
	parseTeamUserPayload(raw)

	// a payload that is not JSON falls through to the shape logger
	parseTeamUserPayload([]byte{0x02, 0x00, 0x01})

	// verify the rows themselves are well formed
	var back [][]interface{}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if len(back) != 3 {
		t.Fatalf("rows: %d", len(back))
	}
	for _, r := range back {
		if u := toTeamUser(r); u.Id == 0 || u.Name == "" {
			t.Fatalf("row not parsed: %+v", u)
		}
	}
}
