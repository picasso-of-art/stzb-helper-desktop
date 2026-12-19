package model

import (
	"log"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Conn is the process-wide database handle, mirroring the original model.Conn.
var Conn *gorm.DB

// indexStatements are replayed right after AutoMigrate. Recovered from the
// binary; the game_reference and map_packet_5028 indexes were dropped together
// with their pages.
var indexStatements = []string{
	"CREATE INDEX IF NOT EXISTS idx_br_attack_name ON battle_report(attack_name)",
	"CREATE INDEX IF NOT EXISTS idx_br_defend_name ON battle_report(defend_name)",
	"CREATE INDEX IF NOT EXISTS idx_br_attack_union_name ON battle_report(attack_union_name)",
	"CREATE INDEX IF NOT EXISTS idx_br_defend_union_name ON battle_report(defend_union_name)",
	"CREATE INDEX IF NOT EXISTS idx_br_attack_hero1_id ON battle_report(attack_hero1_id)",
	"CREATE INDEX IF NOT EXISTS idx_br_defend_hero1_id ON battle_report(defend_hero1_id)",
	"CREATE INDEX IF NOT EXISTS idx_br_npc ON battle_report(npc)",
}

// InitDB opens (creating if needed) the SQLite database named dbName and
// migrates the schema.
//
// Recovered shape: DSN is "<name>.db?cache=shared&mode=rwc" with backslashes
// turned into forward slashes; models are AutoMigrated, then the index
// statements are executed.
func InitDB(dbName string) *gorm.DB {
	dsn := dbName + ".db?cache=shared&mode=rwc"
	dsn = strings.Replace(dsn, "\\", "/", -1)
	log.Println("数据库连接:", dsn)

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Println("数据库连接失败:", err)
		return nil
	}
	Conn = db

	// 逐表迁移：某张表失败（例如索引已存在）不应影响其它表
	models := []interface{}{
		&TeamUser{},
		&Report{},
		&BattleReport{},
		&PowerRank{},
		&PlayerTeam{},
		&GroupWuStats{},
		&PlayerBook{},
	}
	for _, m := range models {
		if err := db.AutoMigrate(m); err != nil {
			log.Printf("数据库迁移失败(%T，已跳过): %v", m, err)
		}
	}

	for _, stmt := range indexStatements {
		if err := db.Exec(stmt).Error; err != nil {
			log.Println("创建索引失败:", stmt, err)
		}
	}

	log.Println("数据库初始化完成:", dsn)
	return db
}
