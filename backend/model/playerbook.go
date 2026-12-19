package model

// PlayerBook 是主公簿采集记录：每打开一次别人的主公簿，就按 role_id 记一条。
// 同一个人反复打开只更新，不重复插入。
type PlayerBook struct {
	Id           int    `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	RoleID       string `json:"role_id" gorm:"column:role_id;index"`
	RoleName     string `json:"role_name" gorm:"column:role_name;index"`
	AllianceName string `json:"alliance_name" gorm:"column:alliance_name"`
	GroupName    string `json:"group_name" gorm:"column:group_name"`
	ServerName   string `json:"server_name" gorm:"column:server_name"`
	Power        int    `json:"power" gorm:"column:power"`
	MainCity     string `json:"main_city" gorm:"column:main_city"`
	MainCityWid  int64  `json:"main_city_wid" gorm:"column:main_city_wid"`
	LoginDays    int    `json:"login_days" gorm:"column:login_days"`
	MaxWu        int    `json:"max_wu" gorm:"column:max_wu"`
	MaxPower     int    `json:"max_power" gorm:"column:max_power"`
	MaxKill      int    `json:"max_kill_season" gorm:"column:max_kill_season"`
	SeasonCount  int    `json:"season_count" gorm:"column:season_count"`
	Zhou         int    `json:"zhou" gorm:"column:zhou"`
	IP           string `json:"ip" gorm:"column:ip"`
	Region       string `json:"region" gorm:"column:region"`
	UpdatedAt    int64  `json:"updated_at" gorm:"column:updated_at;index"`
}

func (PlayerBook) TableName() string { return "player_book" }
