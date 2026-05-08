# 验证说明

> 日期：2026-05-08
> 执行者：Codex

## 第一轮开发验证

- 已初始化 Go 服务端工程。
- 已接入 MySQL：`192.168.1.124:3306`，数据库 `farm-game`。
- 已接入 Redis：`127.0.0.1:6379`，DB `6`。
- 已执行 `go run ./cmd/migrate`，migration 成功。
- 已重复执行 `go run ./cmd/migrate`，确认已应用迁移不会重复执行。
- 已执行 `go test ./...`，全部通过。
- 已启动 API Server，并验证 `GET /healthz` 返回 `ok`。
- 已验证 `POST /api/auth/login`，玩家 `10001` 登录成功。
- 已验证 `GET /api/auth/session`，能解析当前玩家并返回数值型 `playerId`。
- 已验证 `GET /api/farm/me`，初始地块数量为 `6`。
- 已验证 `GET /api/inventory`，初始 `seed_carrot` 数量为 `20`。
- 已重复登录玩家 `10001`，确认初始地块和种子不会重复发放。

## 当前范围

- 已完成文档第 17.1 第一轮迭代的主体功能：工程基座、配置、MySQL、Redis、migration、健康检查、mock 登录、session 鉴权、玩家初始化、农场查询、背包查询。
- `deployments/docker-compose.yaml` 已提供 server 和 worker 服务定义，但当前机器未安装 Docker，因此 Docker Compose 未在本机验证。

## 后续验证重点

- 第二轮实现种植和收获后，需要补充配置快照、收获幂等、金币流水一致性和 Outbox 消费测试。

## 第二轮开发验证

- 已实现作物配置和等级配置加载。
- 已实现 `POST /api/farm/plant`。
- 已实现农场查询的作物状态懒计算。
- 已实现 `POST /api/farm/harvest`。
- 已实现种植扣种子和 `item_ledger`。
- 已实现收获加金币、加经验、升级计算和 `wallet_ledger`。
- 已实现 `idempotency_request` 幂等缓存。
- 已实现 `outbox_event` 写入。
- 已实现 Worker 领取 pending Outbox 并标记 `done`。
- 已执行 `go test ./...`，全部通过。
- 已验证玩家 `20002` 种植 `crop_carrot` 后，`seed_carrot` 从 `20` 扣减到 `19`。
- 已验证成熟前收获返回 `plot_not_mature`。
- 已将测试地块调整为成熟后执行收获，获得 `goldGain=100`、`expGain=30`。
- 已验证重复同一个收获 `requestId` 返回同一结果，金币不重复增加。
- 已验证使用新 `requestId` 收获已清空地块返回 `crop_not_planted`。
- 已验证 `player_wallet.gold` 与 `wallet_ledger.balance_after` 均为 `200`。
- 已验证 Worker 消费 2 条 Outbox 事件后，pending 为 `0`，done 为 `2`。

## 第三轮开发验证

- 已实现化肥配置加载。
- 已实现新玩家初始化发放 `fert_quick=3`。
- 已实现 `POST /api/farm/fertilize`。
- 已实现施肥扣减 `player_item` 和 `item_ledger`。
- 已实现 `plot_fertilizer_record` 写入。
- 已实现施肥缩短 `mature_at` 和 `wither_at`。
- 已实现施肥幂等和 Outbox 写入。
- 已执行 `go test ./...`，全部通过。
- 已验证玩家 `30003` 初始 `fert_quick=3`。
- 已验证第一次施肥后 `fert_quick=2`，成熟时间提前 `3600` 秒。
- 已验证重复同一个施肥 `requestId` 不重复扣化肥。
- 已验证第二次不同 `requestId` 施肥成功，`fert_quick=1`，`fertilizer_count=2`。
- 已验证第三次施肥被拒绝；由于第二次施肥后作物已成熟，返回 `plot_not_growing`。
- 已验证施肥流水数量为 `2`，施肥记录数量为 `2`。
- 已验证 Worker 消费本轮 Outbox 后，pending 为 `0`。

## 第四轮开发验证

- 已实现好友申请、待处理列表、接受、拒绝、好友列表和删除接口。
- 已实现规范化好友边 `friend_edge`，用单行记录保证好友关系双向一致。
- 已实现 `GET /api/farm/visit/:targetPlayerId`，非好友访问返回 `403 not_friends`。
- 已实现 `POST /api/farm/steal`，包含好友校验、地块行锁、成熟状态校验、单地块偷取次数、每日偷菜次数、好友每日偷菜次数和幂等缓存。
- 已实现偷菜经济流水：扣减目标地块 `remaining_yield`，给偷菜者增加金币并写入 `wallet_ledger`，同时写入 `plot_steal_record` 和 Outbox `FarmStolen`。
- 已修复同一玩家对同一 `plot_instance_id` 使用不同 `requestId` 重复偷菜时触发 MySQL 唯一键导致 `500` 的问题；现在返回 `400 steal_limit_exceeded`。
- 已增强 `cmd/devcheck`，支持核验偷菜记录数、偷菜金币流水数、每日偷菜计数和 Outbox 状态。
- 已执行 `go test ./...`，全部通过。
- 已使用玩家 `41004` 和 `41005` 验证完整链路：非好友访问和偷菜均返回 `403 not_friends`。
- 已验证 `41005` 向 `41004` 发送好友申请，`41004` 查询待处理申请并接受后，`41005` 好友列表包含 `41004`。
- 已验证 `41004` 种植 `crop_carrot` 后，使用 `go run ./cmd/devcheck 41004 mature_plot 0` 将测试地块调整为成熟。
- 已验证 `41005` 偷取 `41004` 成熟地块成功，返回 `stolenYield=10`、`goldGain=10`、`gold=110`。
- 已验证重复同一个偷菜 `requestId` 返回相同结果，金币和偷菜记录不重复增加。
- 已验证同一玩家换新 `requestId` 重复偷同一地块返回 `400 steal_limit_exceeded`。
- 已验证 `go run ./cmd/devcheck 41005` 返回 `stealRecordCount=1`、`stealLedgerCount=1`、`dailyStealCount=1`。
- 已启动 Worker 消费 Outbox，验证 `outboxPending=0`、`outboxDone=9`。
