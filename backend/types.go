package main

// Data structures that live in package main. Field names, types, order and
// struct tags are recovered verbatim from the binary's runtime type metadata.

// PlayerTeam is one player's representative team (best level per hero1).
type PlayerTeam struct {
	PlayerName   string `json:"player_name"`
	BattleID     int    `json:"battle_id"`
	Hero1ID      int    `json:"hero1_id"`
	Hero2ID      int    `json:"hero2_id"`
	Hero3ID      int    `json:"hero3_id"`
	Hero1Level   int    `json:"hero1_level"`
	Hero2Level   int    `json:"hero2_level"`
	Hero3Level   int    `json:"hero3_level"`
	Hero1Star    int    `json:"hero1_star"`
	Hero2Star    int    `json:"hero2_star"`
	Hero3Star    int    `json:"hero3_star"`
	TotalStar    int    `json:"total_star"`
	Hp           int    `json:"hp"`
	AllSkillInfo string `json:"all_skill_info"`
	Role         string `json:"role"`
	Time         int    `json:"time"`
	Gear         string `json:"gear"`
	HeroType     string `json:"hero_type"`
	Idu          string `json:"idu"`
}

// TeamWinRate is per-player aggregated win rate.
type TeamWinRate struct {
	PlayerName   string  `json:"player_name"`
	Hero1Id      int64   `json:"hero1_id"`
	Hero2Id      int64   `json:"hero2_id"`
	Hero3Id      int64   `json:"hero3_id"`
	Hero1Level   int64   `json:"hero1_level"`
	Hero2Level   int64   `json:"hero2_level"`
	Hero3Level   int64   `json:"hero3_level"`
	Hero1Star    int64   `json:"hero1_star"`
	Hero2Star    int64   `json:"hero2_star"`
	Hero3Star    int64   `json:"hero3_star"`
	TotalStar    int64   `json:"total_star"`
	TotalBattles int64   `json:"total_battles"`
	WinCount     int64   `json:"win_count"`
	LossCount    int64   `json:"loss_count"`
	DrawCount    int64   `json:"draw_count"`
	WinRate      float64 `json:"win_rate"`
	LastTime     int64   `json:"last_time"`
	Idu          string  `json:"idu"`
	AllSkillInfo string  `json:"all_skill_info"`
	Role         string  `json:"role"`
}

// TeamWinRateByTeam is per-team aggregated win rate.
type TeamWinRateByTeam struct {
	Hero1Id      int64   `json:"hero1_id"`
	Hero2Id      int64   `json:"hero2_id"`
	Hero3Id      int64   `json:"hero3_id"`
	Hero1Level   int64   `json:"hero1_level"`
	Hero2Level   int64   `json:"hero2_level"`
	Hero3Level   int64   `json:"hero3_level"`
	Hero1Star    int64   `json:"hero1_star"`
	Hero2Star    int64   `json:"hero2_star"`
	Hero3Star    int64   `json:"hero3_star"`
	TotalStar    int64   `json:"total_star"`
	TotalBattles int64   `json:"total_battles"`
	WinCount     int64   `json:"win_count"`
	LossCount    int64   `json:"loss_count"`
	DrawCount    int64   `json:"draw_count"`
	WinRate      float64 `json:"win_rate"`
	LastTime     int64   `json:"last_time"`
	AllSkillInfo string  `json:"all_skill_info"`
	Role         string  `json:"role"`
	Players      string  `json:"players"`
}

// GroupWu is per-group 武勋 aggregation.
type GroupWu struct {
	Group        string  `json:"group"`
	MemberCount  int     `json:"member_count"`
	TotalWu      int     `json:"total_wu"`
	AverageWu    float64 `json:"average_wu"`
	ZeroWuCount  int     `json:"zero_wu_count"`
}

// LeaderboardPlayer is one leaderboard row.
type LeaderboardPlayer struct {
	Rank            int    `json:"rank"`
	Name            string `json:"name"`
	UserID          int    `json:"user_id"`
	RoleID          string `json:"role_id"`
	Power           int    `json:"power"`
	Level           int    `json:"level"`
	LandCount       int    `json:"land_count"`
	Region          int    `json:"region"`
	RegionName      string `json:"region_name"`
	RefreshTime     int64  `json:"refresh_time"`
	Area            int    `json:"area"`
	FortCount       int    `json:"fort_count"`
	Force           int    `json:"force"`
	ShuChengCount   int    `json:"shu_cheng_count"`
	BranchCityCount int    `json:"branch_city_count"`
	TotalMember     int    `json:"total_member"`
	TotalNpcCity    int    `json:"total_npc_city"`
	UnionID         int    `json:"union_id"`
	JoinedUnionID   int    `json:"joined_union_id"`
}

// LeaderboardRegionStat is the per-region distribution used by the pie chart.
type LeaderboardRegionStat struct {
	Region  int     `json:"region"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

// LeaderboardSnapshot is what the 排行榜 page renders.
type LeaderboardSnapshot struct {
	Kind       string                  `json:"kind"`
	UpdatedAt  int64                   `json:"updated_at"`
	Total      int                     `json:"total"`
	Self       *LeaderboardPlayer      `json:"self"`
	Rows       []LeaderboardPlayer     `json:"rows"`
	RegionStat []LeaderboardRegionStat `json:"region_stat"`
}

// BattleMonitorHeroRef is a resolved hero reference inside a battle result.
type BattleMonitorHeroRef struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	UniqueName string `json:"unique_name"`
	Quality    string `json:"quality"`
	Faction    string `json:"faction"`
	UnitType   string `json:"unit_type"`
	Cost       string `json:"cost"`
	MethodID   string `json:"method_id"`
	MethodName string `json:"method_name"`
}

// BattleMonitorTeam is one side's team in a monitored battle.
type BattleMonitorTeam struct {
	PlayerName   string `json:"player_name"`
	UnionName    string `json:"union_name"`
	BattleID     int    `json:"battle_id"`
	Hero1ID      int    `json:"hero1_id"`
	Hero2ID      int    `json:"hero2_id"`
	Hero3ID      int    `json:"hero3_id"`
	Hero1Level   int    `json:"hero1_level"`
	Hero2Level   int    `json:"hero2_level"`
	Hero3Level   int    `json:"hero3_level"`
	Hero1Star    int    `json:"hero1_star"`
	Hero2Star    int    `json:"hero2_star"`
	Hero3Star    int    `json:"hero3_star"`
	TotalStar    int    `json:"total_star"`
	Hp           int    `json:"hp"`
	AllSkillInfo string `json:"all_skill_info"`
	Role         string `json:"role"`
	Time         int    `json:"time"`
	Gear         string `json:"gear"`
	HeroType     string `json:"hero_type"`
	Idu          string `json:"idu"`
}

// BattleMonitorBattleResult is the decoded result block of a monitored battle.
type BattleMonitorBattleResult struct {
	ResultID           string                `json:"result_id"`
	BattleID           int                   `json:"battle_id"`
	MarchID            string                `json:"march_id"`
	Result             string                `json:"result"`
	ResultText         string                `json:"result_text"`
	TroopResult        string                `json:"troop_result"`
	TroopResultText    string                `json:"troop_result_text"`
	ReportTime         int64                 `json:"report_time"`
	Wid                int                   `json:"wid"`
	WidText            string                `json:"wid_text"`
	TargetWid          int                   `json:"target_wid"`
	TargetWidText      string                `json:"target_wid_text"`
	OurTroopsBefore    int                   `json:"our_troops_before"`
	OurTroopsAfter     int                   `json:"our_troops_after"`
	LandTroopsBefore   int                   `json:"land_troops_before"`
	LandTroopsAfter    int                   `json:"land_troops_after"`
	AttackerHeroIDs    []int                 `json:"attacker_hero_ids"`
	DefenderHeroIDs    []int                 `json:"defender_hero_ids"`
	AttackerHeroes     []BattleMonitorHeroRef `json:"attacker_heroes"`
	DefenderHeroes     []BattleMonitorHeroRef `json:"defender_heroes"`
	MatchedHeroCount   int                   `json:"matched_hero_count"`
	UnmatchedHeroIDs   []int                 `json:"unmatched_hero_ids"`
	RawPayload         string                `json:"raw_payload"`
	CompactPayload     string                `json:"compact_payload"`
}

// BattleMonitorRecord is one monitored march/battle.
type BattleMonitorRecord struct {
	ID             int                        `json:"id"`
	CmdID          int                        `json:"cmd_id"`
	Ts             int64                      `json:"ts"`
	ReceivedAt     int64                      `json:"received_at"`
	MainID         string                     `json:"main_id"`
	PlayerID       int                        `json:"player_id"`
	AttackerName   string                     `json:"attacker_name"`
	AttackUnionName string                    `json:"attack_union_name"`
	Wid            int                        `json:"wid"`
	WidText        string                     `json:"wid_text"`
	TargetWid      int                        `json:"target_wid"`
	TargetWidText  string                     `json:"target_wid_text"`
	ArriveTime     int64                      `json:"arrive_time"`
	MarchState     int                        `json:"march_state"`
	RawSize        int                        `json:"raw_size"`
	RawKey         string                     `json:"raw_key,omitempty"`
	RawPreview     string                     `json:"raw_preview,omitempty"`
	Parsed         bool                       `json:"parsed"`
	ParseStatus    string                     `json:"parse_status"`
	RecordType     string                     `json:"record_type"`
	Result         string                     `json:"result"`
	ResultText     string                     `json:"result_text"`
	BattleResult   *BattleMonitorBattleResult `json:"battle_result,omitempty"`
	Teams          []BattleMonitorTeam        `json:"teams"`
}

// BattleMonitorSnapshot is what the 战场监控 page renders.
type BattleMonitorSnapshot struct {
	UpdatedAt int64                `json:"updated_at"`
	Total     int                  `json:"total"`
	Active    int                  `json:"active"`
	Rows      []BattleMonitorRecord `json:"rows"`
}

// --- internal helpers (not serialised to the UI) ---

type battleMonitorCandidate struct {
	mainID          string
	ownerID         string
	attackerName    string
	attackUnionName string
	wid             int
	targetWid       int
	arriveTime      int64
	ts              int64
	marchState      int
	score           int
}

type packetBufferState struct {
	buf     []byte
	waiting bool
}

type teamAcc struct {
	TeamWinRateByTeam
	playerSet map[string]bool
}
