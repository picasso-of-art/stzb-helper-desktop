package model

// power_rank.go ports the original model/power_rank.go: the 势力值排行榜 is kept
// in its own table, replaced wholesale on every push (cmd 700).

import (
	"gorm.io/gorm"
)

// PowerRank is one row of the 势力值排行榜.
type PowerRank struct {
	ID         int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PlayerID   int64  `gorm:"index:idx_power_rank_player" json:"player_id"`
	PlayerName string `gorm:"index:idx_power_rank_name" json:"player_name"`
	UnionName  string `gorm:"index:idx_power_rank_union" json:"union_name"`
	Region     int    `json:"region"`
	RegionName string `json:"region_name"`
	PowerValue int64  `json:"power_value"`
	Rank       int    `json:"rank"`
}

func (PowerRank) TableName() string { return "power_rank" }

// SavePowerRank replaces the whole table inside one transaction, exactly like
// the original: delete everything, then insert the new snapshot.
func SavePowerRank(data []PowerRank) error {
	if Conn == nil || len(data) == 0 {
		return nil
	}
	return Conn.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1 = 1").Delete(&PowerRank{}).Error; err != nil {
			return err
		}
		for i := range data {
			if err := tx.Create(&data[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetPowerRankList returns the snapshot ordered by rank (300 rows by default).
func GetPowerRankList(limit int) ([]PowerRank, error) {
	if Conn == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 300
	}
	var out []PowerRank
	if err := Conn.Model(&PowerRank{}).Order("rank ASC").Limit(limit).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// CountPowerRank reports how many rows the current snapshot holds.
func CountPowerRank() int64 {
	if Conn == nil {
		return 0
	}
	var n int64
	Conn.Model(&PowerRank{}).Count(&n)
	return n
}
