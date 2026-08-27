# BlastFurnaceTRT 高炉煤气余压发电与并网控制平台

基于 Go 实现的高炉煤气余压发电与并网控制平台项目，一款后端服务，完成透平升速并网、甩负荷旁通与解列停运的顺序控制。

## 项目简介

高炉煤气余压发电装置（TRT）把炉顶煤气的压力能转化为电能。本平台负责透平从启动、升速、并网、发电、甩负荷保护到解列停运的全过程顺序控制，确保润滑油压、导叶开度、转速同步窗口、轴封供气、旁通阀和除尘压差联锁按正确次序动作。

## 核心能力

- 润滑油压持久化与导叶开启联锁：润滑油压建立并落盘之后才允许放开导叶。
- 并网同步窗口：转速进入同步窗口后断路器才能合闸，避免带转速差冲击电网。
- 甩负荷保护：电网甩负荷时旁通阀先打开，导叶再跟进泄放，抑制煤气压力尖峰。
- 轴封供气顺序：轴封供气建立之后才允许投入盘车，防止煤气漏入轴承箱。
- 除尘压差闩锁：压差联锁动作后完成清灰、压差恢复即自动解锁。
- 并发指令仲裁：负荷指令与调速器自动调节共用同一导叶目标，手动停运与电网跳闸收敛为同一条停运流程。
- 文件型持久化存储：全部运行状态与审计记录落盘，服务重启后按已落盘数据恢复。

## 技术栈

- 语言与工具链：Go 1.23（GOTOOLCHAIN=local，离线 vendor 构建）。
- 依赖：github.com/go-chi/chi/v5（HTTP 路由）、github.com/google/uuid（标识生成）。
- 存储：文件型 JSON 持久化，无外部数据库依赖。
- 前端：turbine、grid、seal、alarms 四个中文控制台页面，通过 HTTP JSON API 实时刷新。

## 目录结构

```
cmd/trtd           程序入口，组装全部服务并启动 HTTP 服务
internal/domain    领域类型、状态机与错误定义
internal/ns        电站命名空间与机组注册
internal/store     文件型持久化存储
internal/audit     运行审计记录
internal/turbine   透平本体（转速、振动、盘车）
internal/guide     导叶控制（开度、目标、泄放、释放）
internal/lube      润滑油系统（油压、油位）
internal/seal      轴封供气
internal/governor  调速器（转速窗口、标定曲线、甩负荷）
internal/sync      并网与解列（断路器、跳闸、停运仲裁）
internal/grid      电网侧（母线、负荷、甩负荷事件）
internal/bypass    旁通阀（开闭、压力闩锁）
internal/dust      除尘器（压差、清灰、闩锁）
internal/console   HTTP API 与前端页面
web                前端页面
```

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/trtd -addr :8098 -data ./data
```

服务启动后访问：

- 透平控制台：http://127.0.0.1:8098/pages/turbine
- 并网控制台：http://127.0.0.1:8098/pages/grid
- 轴封控制台：http://127.0.0.1:8098/pages/seal
- 告警中心：http://127.0.0.1:8098/pages/alarms

## 主要 API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /api/health | 健康检查 |
| GET | /api/units | 机组列表 |
| GET | /api/units/{id}/state | 机组聚合状态 |
| POST | /api/units/{id}/start | 升速并网启动流程 |
| POST | /api/units/{id}/stop | 解列停运流程 |
| POST | /api/units/{id}/shed | 甩负荷保护流程 |
| POST | /api/units/{id}/trip | 发电机保护跳闸 |
| POST | /api/units/{id}/dispatch | 调度负荷指令 |
| POST | /api/units/{id}/recalibrate | 调速器标定 |
| GET | /api/alarms | 告警与闩锁状态 |

## Docker

```bash
bash build_benzhi_docker.sh
```

镜像基于 golang:1.23 构建，使用离线 vendor 依赖，容器内执行 go build；运行镜像保留完整 Go 工具链，便于在容器内继续编译与测试。
