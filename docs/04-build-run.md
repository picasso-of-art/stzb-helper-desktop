# 构建与运行

## 环境

| 组件 | 版本 | 备注 |
| --- | --- | --- |
| Go | 1.26+ | `go.mod` 里写的就是 1.26 |
| Node | 20+ | 前端构建 |
| pnpm | 9+ | 或 npm，锁文件是 pnpm 的 |
| Npcap | 最新 | Windows 安装时**必须勾选 WinPcap API-compatible Mode** |

Npcap 没装或没勾兼容模式，程序能启动但抓不到任何包，界面上会一直是空的。

## 构建顺序（重要）

前端产物要被 Go 内嵌，所以**先建前端，再编后端**。仓库里不带 `frontend/dist`，直接 `go build` 会因为 `embed` 找不到文件而失败。

```powershell
# 1) 前端（产物必须落在 backend/frontend/dist，Go 的 //go:embed 认这个路径）
cd frontend
pnpm install
pnpm build:wails

# 2) 后端
cd ../backend
$env:CGO_ENABLED = "0"
go build -tags "desktop production" -ldflags "-w -s -H windowsgui" -o stzbHelper.exe .
```

`-H windowsgui` 去掉控制台窗口；`-w -s` 去掉符号表和调试信息，体积能小一半。

> `backend/main.go` 里是 `//go:embed all:frontend/dist`，所以前端产物必须在 `backend/frontend/dist`。`pnpm build` 默认只输出到 `frontend/dist`，用上面的 `build:wails` 一步到位，或者手动把 `frontend/dist` 复制过去。

> **字体**：`src/style.css` 里引用了 `../assets/font/GeistVariableVF.woff2`，这个字体文件不在仓库里（体积和授权都不适合放）。`vite build` 遇到它会报找不到文件，处理方式二选一：删掉那段 `@font-face` 用系统字体，或者自己把字体放到 `frontend/assets/font/` 下。

## 依赖

```go
require (
    github.com/glebarez/sqlite  v1.11.0   // 纯 Go SQLite
    github.com/google/gopacket  v1.1.19   // 抓包
    github.com/wailsapp/wails   v2.12.0   // 桌面壳
    golang.org/x/sys            v0.30.0
    gorm.io/gorm                v1.31.1
)
```

`CGO_ENABLED=0` 是刻意的：SQLite 用纯 Go 驱动，抓包用 npcap 的 DLL（运行时加载，不需要编译期 CGO）。这样产出的 exe 是单文件，拷到别的机器上只要有 npcap 就能跑。

国内拉依赖慢的话：

```powershell
$env:GOPROXY = "https://goproxy.cn,direct"
```

## 第一次运行

1. **右键 → 以管理员身份运行**。npcap 打开网卡需要管理员权限，否则 `pcap.OpenLive` 直接失败。
2. 启动后进入"选择数据库"页：选一个已有的 `.db`，或点新建（输入名字即可，文件会自动创建并建表）。
3. 进主界面，确认日志页没有 `查找网卡失败` / `打开网卡失败`。
4. 打开游戏客户端并进入地图、打开一个战报页面，观察日志里是否出现 `cmd=92` / `cmd=3686` 之类的记录。
5. 有数据后，战报/主公簿/战场监控页会自动刷新。

## 抓不到数据时先看这三处

| 检查点 | 期望 |
| --- | --- |
| 日志页第一行 | 列出了至少一张网卡 |
| 日志里是否有"帧" | 有帧说明端口/过滤器对上了 |
| 数据库文件大小 | 有流量后应该开始增长 |

## 打包分发

程序不写注册表、不装服务、不建快捷方式。分发就是：

```
stzbHelper.exe
refnames.json        # 必须和 exe 同目录
<你的>.db            # 首次运行或自己新建
```

目标机器仍需自备 Npcap。

## 测试

```powershell
cd backend
go test ./...
```

测试用**构造的假报文**固定字段位置（`*_test.go`），不需要真实流量、不需要数据库、不联网。看到 `测试玩家#1000001`、`203.0.113.10` 这类值不要以为是真实数据——那是脱敏后的固定样例。

## 离线重建队伍缓存

`player_team` 是派生表，删掉不会丢原始战报：

```powershell
cd backend
go run ./cmd/rebuild
```

它会读当前库里的 `battle_report`，按规则重建 `player_team`。
