# 数据模型

存储是 SQLite，ORM 用 GORM，驱动用**纯 Go 实现**的 `glebarez/sqlite`（不依赖 CGO，`CGO_ENABLED=0` 也能编译出单文件 exe）。

## 连接

```go
dsn := dbName + ".db?cache=shared&mode=rwc"
dsn = strings.Replace(dsn, "\\", "/", -1)   // SQLite DSN 不认 Windows 分隔符
```

`cache=shared` 让进程内多个连接共享页缓存；这也是"抓包写入 + 界面查询"同时进行时不容易 `database is locked` 的原因。

## 七张表

| 表 | 模型 | 作用 |
| --- | --- | --- |
| `battle_report` | `BattleReport` | 每条战报一行：攻守双方、三将、战法、胜负、伤兵、是否 NPC |
| `player_team` | `PlayerTeam` | **派生缓存**：从 `battle_report` 重建出的"玩家→队伍"，界面的队伍查询/胜率都读它 |
| `player_book` | `PlayerBook` | 主公簿采集记录，按 `role_id` 去重更新 |
| `team_user` | `TeamUser` | 同盟成员名单 |
| `power_rank` | `PowerRank` | 势力值排行榜快照 |
| `group_wu_stats` | `GroupWuStats` | 按分组统计的武将使用情况 |
| `report` | `Report` | 简要战报（未开详细模式时） |

## player_book 关键字段

```go
Id, RoleID, RoleName, AllianceName, GroupName, ServerName,
Power, MainCity, MainCityWid, LoginDays,
MaxWu, MaxPower, MaxKill, SeasonCount, Zhou,
IP, Region, UpdatedAt
```

采集策略：**同一 `role_id` 反复采集只更新，不重复插入**，`updated_at` 记最后一次采集时间。

> 关于 `IP` / `Region`：这两个值来自主公簿页面自带的"登录地"展示。程序只把它存进**本机**数据库，不上传、不联网。如果你不想收集，删掉这两个字段并同步去掉 `parse_book.go` 里的赋值即可，其余逻辑不受影响。

## player_team 的重建规则

这张表不是采来的，是**算出来的**。规则原样保留了原程序的几个怪癖，因为它们决定了界面看到的结果：

| 规则 | 原因 |
| --- | --- |
| `idu` 只取第一个逗号前的部分 | 游戏给的 `idu` 是 `"a,b"` 形式，后半段是时间戳之类的噪声 |
| 最新一战覆盖旧的 | 队伍会变，取最近的才反映现状 |
| NPC 战斗产生的行**整条删除** | 打地不算玩家队伍 |
| `hp` 强制为 0 | 战报里这个字段不可靠，游戏也不在这里同步 |
| 新战报若三将里有 ID 为 0 的，**不覆盖**已有行 | 否则会出现"三将变俩"的残缺队伍把完整记录顶掉 |
| 装备（gear）不从战报填 | 战报里没有装备信息，硬填会造假 |

重建时机：启动时全量（`cmd/rebuild` 可离线跑），每批战报入库后增量。

## 索引

迁移后立刻执行的索引（`model/db.go`）：

```sql
CREATE INDEX idx_br_attack_name        ON battle_report(attack_name);
CREATE INDEX idx_br_defend_name        ON battle_report(defend_name);
CREATE INDEX idx_br_attack_union_name  ON battle_report(attack_union_name);
CREATE INDEX idx_br_defend_union_name  ON battle_report(defend_union_name);
CREATE INDEX idx_br_attack_hero1_id    ON battle_report(attack_hero1_id);
CREATE INDEX idx_br_defend_hero1_id    ON battle_report(defend_hero1_id);
CREATE INDEX idx_br_npc                ON battle_report(npc);
```

都是围绕界面上真实的查询路径建的：按玩家名查、按同盟查、按阵容一将查、排除 NPC。

## 迁移策略

```go
for _, m := range []interface{}{&TeamUser{}, &Report{}, &BattleReport{},
    &PowerRank{}, &PlayerTeam{}, &GroupWuStats{}, &PlayerBook{}} {
    if err := db.AutoMigrate(m); err != nil {
        log.Printf("数据库迁移失败(%T，已跳过): %v", m, err)  // 单表失败不阻断
    }
}
```

**逐表、失败跳过。** 老库里可能已经存在同名索引或列类型冲突，一张表迁移失败不应该让整个程序起不来——数据能看多少是多少，比白屏好。

## 体积

一个赛季（几百人、上万条战报）通常在 50–200 MB。`player_team` 因为是派生数据，删了能重建，适合定期清理。

## 备份

`*.db` 就是全部数据。复制一份 `.db` 到别处即完成备份（`cache=shared` 下建议先关程序，或用 SQLite 的 `VACUUM INTO`）。
