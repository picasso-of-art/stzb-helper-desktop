package main

// app_heroes.go exposes the hero id -> 中文名 dictionary.
//
// The names live in game_reference (kind='hero', ref_id, name), which the
// original app filled from the netease config. The 资料查询 page was removed,
// but the table is still there in existing databases, so the UI can map the
// numeric hero ids it gets from the statistics queries.

import (
	"log"
	"sync"

	"stzbHelper/global"
)

// GetHeroNames returns {"100001":"献帝", ...} so the frontend can render names
// instead of 6-digit ids. Returns an empty object when the table is missing or
// empty (a fresh database), and the UI falls back to the id.
func (a *App) GetHeroNames() string {
	names := map[int]string{}
	if db == nil {
		return responseData(names)
	}

	var rows []struct {
		RefID int
		Name  string
	}
	err := db.Raw("SELECT ref_id, name FROM game_reference WHERE kind = 'hero' AND name <> ''").
		Scan(&rows).Error
	if err != nil {
		// the table only exists if the reference data was ever synced
		log.Println("读取武将名失败:", err)
		return responseData(names)
	}
	for _, r := range rows {
		if r.RefID != 0 && r.Name != "" {
			names[r.RefID] = r.Name
		}
	}
	log.Printf("武将名字典: %d 条", len(names))
	return global.Response{Data: names}.Success()
}

var (
	heroNameMu    sync.Mutex
	heroNameCache map[int]string
)

// heroNameOf returns the 中文名 of a hero id, using a process-wide cache.
func heroNameOf(id int) (string, bool) {
	if id == 0 {
		return "", false
	}
	heroNameMu.Lock()
	defer heroNameMu.Unlock()

	if heroNameCache == nil {
		heroNameCache = map[int]string{}
		if db != nil {
			var rows []struct {
				RefID int
				Name  string
			}
			if err := db.Raw("SELECT ref_id, name FROM game_reference WHERE kind = 'hero' AND name <> ''").Scan(&rows).Error; err == nil {
				for _, r := range rows {
					if r.RefID != 0 && r.Name != "" {
						heroNameCache[r.RefID] = r.Name
					}
				}
			}
		}
	}
	name, ok := heroNameCache[id]
	return name, ok
}

// invalidateHeroNameCache drops the cache (call after the database changes).
func invalidateHeroNameCache() {
	heroNameMu.Lock()
	heroNameCache = nil
	heroNameMu.Unlock()
}
