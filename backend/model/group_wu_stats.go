package model

// group_wu_stats.go ports the original model/group_wu_stats.go: 分组武勋 is kept
// as a per-ISO-week snapshot built from team_user.

import "time"

// GroupWuStats is one week's snapshot of a group's 武勋 figures.
type GroupWuStats struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Group       string    `json:"group" gorm:"column:group;index:idx_group_wu_stats_group"`
	MemberCount int       `json:"member_count" gorm:"column:member_count"`
	TotalWu     int       `json:"total_wu" gorm:"column:total_wu"`
	AverageWu   int       `json:"average_wu" gorm:"column:average_wu"`
	ZeroWuCount int       `json:"zero_wu_count" gorm:"column:zero_wu_count"`
	LastUpdate  time.Time `json:"last_update" gorm:"column:last_update;index:idx_group_wu_stats_update"`
	WeekOfYear  int       `json:"week_of_year" gorm:"column:week_of_year;index:idx_group_wu_stats_week"`
}

func (GroupWuStats) TableName() string { return "group_wu_stats" }

// GetCurrentWeek returns the current ISO week number.
func GetCurrentWeek() int {
	_, week := time.Now().ISOWeek()
	return week
}

// RefreshGroupWuStats recomputes this week's snapshot from team_user.
func RefreshGroupWuStats() error {
	if Conn == nil {
		return nil
	}

	week := GetCurrentWeek()

	if err := Conn.Exec("DELETE FROM group_wu_stats WHERE week_of_year = ?", week).Error; err != nil {
		return err
	}

	sql := "INSERT INTO group_wu_stats (`group`, member_count, total_wu, average_wu, zero_wu_count, last_update, week_of_year) " +
		"SELECT `group`, COUNT(*) as member_count, SUM(wu) as total_wu, ROUND(AVG(wu)) as average_wu, " +
		"SUM(CASE WHEN wu = 0 THEN 1 ELSE 0 END) as zero_wu_count, CURRENT_TIMESTAMP, ? " +
		"FROM team_user GROUP BY `group`"

	return Conn.Exec(sql, week).Error
}

// GetGroupWuStats returns this week's snapshot.
func GetGroupWuStats() ([]GroupWuStats, error) {
	if Conn == nil {
		return nil, nil
	}
	var out []GroupWuStats
	if err := Conn.Where("week_of_year = ?", GetCurrentWeek()).Order("total_wu DESC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}
