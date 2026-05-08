# 社交农场游戏服务端架构设计 V3

> 2026-05-08
> 基于 V2 核心架构（MySQL + Outbox）+ V1 完整开发规划综合整理
> 目标：设计并逐步实现一个类似 QQ 农场的社交种菜服务端

---

## 0. 设计结论

这类游戏服务端最重要的不是一开始拆多少服务，而是保证四件事稳定：

1. **玩法结算清晰**：种植、成熟、偷菜、收获、枯萎、升级必须有确定规则。
2. **资产不出错**：金币、背包、奖励、排行榜必须可追踪、可重试、可对账。
3. **并发可控**：多人偷同一块地、主人收获、重复点击不能造成负数或重复收益。
4. **可以渐进扩展**：初期快速上线，后续根据真实瓶颈拆服务、扩 Redis。

核心技术判断：

- 这类游戏真正困难的是**资产一致性**，不是海量复杂查询。
- 种植、施肥、收获、偷菜、邮件领取，本质都是"小范围多行事务"。
- 地块数量有限，MySQL 行锁和唯一约束比 MongoDB 多文档事务更容易把幂等、对账和结算做对。
- Outbox 模式必须从第一天就有，不能等"后续优化"。

推荐落地路线：

- **阶段 0**：Go 模块化单体 + MySQL + Redis，项目脚手架。
- **阶段 1**：登录与玩家初始化。
- **阶段 2**：农场核心闭环（种植、查询、收获）。
- **阶段 3**：背包与化肥。
- **阶段 4**：好友与偷菜。
- **阶段 5**：邮件、公告、奖励。
- **阶段 6**：排行榜与赛季结算。
- **阶段 7**：管理后台接口。
- **阶段 8**：稳定性与上线准备。
- **阶段 9**（可选）：按压力拆 Game、Player、Wallet、Inventory、Social、Mail、Leaderboard 服务。

---

## 1. 产品范围

### 1.1 核心玩法

- 玩家登录后拥有一块农场。
- 农场包含多个地块，地块随等级解锁。
- 玩家可消耗种子在空地块种植作物。
- 作物经过生长时间后成熟。
- 成熟作物可被主人收获，也可被好友偷取一部分产量。
- 玩家收获获得金币和经验。
- 经验用于农场升级，升级解锁地块、提高每日偷菜上限、提高好友上限。
- 玩家可使用化肥缩短作物成熟时间。

### 1.2 社交玩法

- 添加好友、删除好友、好友申请处理。
- 查看好友农场。
- 偷好友成熟作物。
- 记录好友偷菜行为，用于动态、邮件通知或日志。

### 1.3 运营玩法

- 邮件和附件奖励。
- 公告。
- 排行榜与赛季结算。
- 周榜 Top 榜实物奖励资格。
- 管理后台配置作物、等级、奖励、公告。

### 1.4 MVP 不做或延后

- 复杂装饰系统。
- 宠物、防偷狗、除草、杀虫等扩展玩法。
- 交易市场。
- 公会。
- 复杂实时同步。
- 一开始就 Kubernetes 化。

---

## 2. 技术选型

### 2.1 MVP 版本

| 类型 | 选型 | 说明 |
|---|---|---|
| 语言 | Go | 并发能力好，部署简单 |
| Web 框架 | Gin | 生态成熟，轻量，足够支撑 REST API |
| 主存储 | MySQL 8 | 行锁 + ACID 事务，适合资产一致性场景 |
| 缓存 | Redis | Session、排行榜投影、好友缓存、限流 |
| 数据库迁移 | golang-migrate | 版本化 DDL 管理 |
| 数据访问 | sqlx | SQL 透明，便于控制事务、行锁和唯一约束 |
| 配置 | YAML + 内存缓存 | 初期简单直观，带版本号 |
| 通信 | REST | 单体内部直接调用模块 |
| 部署 | Docker Compose | 本地和初期服务器部署简单 |

### 2.2 服务化版本（阶段 9）

| 类型 | 选型 | 说明 |
|---|---|---|
| 内部通信 | gRPC | 强类型、低延迟 |
| 网关 | Nginx / API Gateway | 鉴权、限流、路由 |
| 消息事件 | Redis Stream / Kafka | Outbox 消费、排行榜投影、通知 |
| 监控 | Prometheus + Grafana | QPS、延迟、错误率、业务指标 |
| 日志 | SLS / Loki | 集中日志和检索 |

---

## 3. 架构设计

### 3.1 MVP 模块化单体

```
微信小程序 / H5
        |
      HTTPS
        |
  Go API Server
        |
        |-- auth         登录、会话、鉴权
        |-- profile      玩家资料展示
        |-- progression  等级、经验、地块解锁
        |-- wallet       金币账户与流水
        |-- inventory    种子、化肥、道具
        |-- farm         地块、作物生命周期、偷菜规则
        |-- social       好友关系、好友申请
        |-- mail         邮件、公告、附件奖励
        |-- rank         排行榜读取、赛季快照
        |-- ops          管理后台、配置发布、审计
        |-- config       作物、等级、化肥配置（内存）
        |
        |-- MySQL 8
        |-- Redis
        |-- Background Worker（Outbox 消费）
```

优点：

- 开发速度快，本地调试简单。
- 没有早期分布式事务复杂度。
- MySQL 单库事务天然保证资产一致性。
- 后续可以按模块边界拆服务。

### 3.2 领域边界

每个模块只负责自己的数据，不越界读写其他模块的主数据：

| 领域 | 负责内容 | 不负责内容 |
|---|---|---|
| `profile` | 昵称、头像、展示信息 | 金币、等级、背包 |
| `progression` | 等级、经验、地块解锁、每日偷菜上限 | 金币流水、背包数量 |
| `wallet` | 金币余额、金币流水 | 物品数量 |
| `inventory` | 种子、化肥、道具库存与流水 | 金币、等级 |
| `farm` | 地块状态、作物结算、偷菜可偷量 | 玩家展示资料、邮件 |
| `social` | 好友关系、申请记录 | 农场结算 |
| `mail` | 邮件、奖励、附件领取 | 地块状态 |
| `rank` | 排行投影、赛季快照、奖励候选 | 资产主数据 |

### 3.3 未来服务化架构（供参考）

```
                    ┌──────────────┐
                    │  微信小程序   │
                    └──────┬───────┘
                           │ HTTPS
                    ┌──────▼───────┐
                    │  API Gateway │
                    └──────┬───────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
   ┌──────▼──────┐  ┌──────▼──────┐  ┌──────▼──────┐
   │ Game Service │  │ Leaderboard │  │ Mail Service │
   └──────┬──────┘  └──────┬──────┘  └──────┬──────┘
          │                │                │
   ┌──────▼──────┐  ┌──────▼──────┐  ┌──────▼──────┐
   │ Player Svc  │  │ Social Svc  │  │  Bag Service │
   └──────┬──────┘  └──────┬──────┘  └──────┬──────┘
          │                │                │
          └────────────────┼────────────────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
       ┌──────▼───┐  ┌─────▼─────┐  ┌──▼──┐
       │  MySQL   │  │   Redis   │  │ OSS │
       └──────────┘  └───────────┘  └─────┘
```

---

## 4. 数据模型

### 4.1 玩家资料

```sql
CREATE TABLE player_profile (
  player_id    BIGINT       NOT NULL PRIMARY KEY,
  open_id      VARCHAR(64)  NOT NULL UNIQUE,
  nickname     VARCHAR(64)  NOT NULL,
  avatar_url   VARCHAR(255) NOT NULL,
  status       TINYINT      NOT NULL DEFAULT 1,  -- 1:active 2:banned
  created_at   DATETIME     NOT NULL,
  updated_at   DATETIME     NOT NULL
);
```

### 4.2 成长进度

```sql
CREATE TABLE player_progression (
  player_id            BIGINT  NOT NULL PRIMARY KEY,
  level                INT     NOT NULL DEFAULT 1,
  exp                  BIGINT  NOT NULL DEFAULT 0,
  unlocked_plot_count  INT     NOT NULL DEFAULT 6,
  daily_steal_limit    INT     NOT NULL DEFAULT 20,
  friend_limit         INT     NOT NULL DEFAULT 50,
  created_at           DATETIME NOT NULL,
  updated_at           DATETIME NOT NULL
);
```

### 4.3 金币账户与流水

```sql
CREATE TABLE player_wallet (
  player_id   BIGINT   NOT NULL PRIMARY KEY,
  gold        BIGINT   NOT NULL DEFAULT 0,
  version     BIGINT   NOT NULL DEFAULT 0,
  updated_at  DATETIME NOT NULL
);

CREATE TABLE wallet_ledger (
  ledger_id      BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id      BIGINT       NOT NULL,
  action         VARCHAR(32)  NOT NULL,   -- harvest / steal / purchase 等
  request_id     VARCHAR(64)  NOT NULL,
  biz_ref_type   VARCHAR(32)  NOT NULL,
  biz_ref_id     VARCHAR(64)  NOT NULL,
  delta_gold     BIGINT       NOT NULL,
  balance_after  BIGINT       NOT NULL,
  created_at     DATETIME     NOT NULL,
  UNIQUE KEY uk_wallet_ledger (player_id, action, request_id),
  KEY idx_player_created (player_id, created_at)
);
```

### 4.4 背包与物品流水

```sql
CREATE TABLE player_item (
  player_id   BIGINT      NOT NULL,
  item_id     VARCHAR(64) NOT NULL,
  quantity    BIGINT      NOT NULL DEFAULT 0,
  version     BIGINT      NOT NULL DEFAULT 0,
  updated_at  DATETIME    NOT NULL,
  PRIMARY KEY (player_id, item_id)
);

CREATE TABLE item_ledger (
  ledger_id      BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id      BIGINT      NOT NULL,
  item_id        VARCHAR(64) NOT NULL,
  action         VARCHAR(32) NOT NULL,   -- plant / fertilize / mail_claim 等
  request_id     VARCHAR(64) NOT NULL,
  delta_quantity BIGINT      NOT NULL,
  balance_after  BIGINT      NOT NULL,
  biz_ref_type   VARCHAR(32) NOT NULL,
  biz_ref_id     VARCHAR(64) NOT NULL,
  created_at     DATETIME    NOT NULL,
  UNIQUE KEY uk_item_ledger (player_id, item_id, action, request_id)
);
```

### 4.5 农场地块

```sql
CREATE TABLE farm_plot (
  player_id               BIGINT       NOT NULL,
  plot_index              INT          NOT NULL,
  plot_instance_id        VARCHAR(64)  NULL,       -- 本轮种植实例，清空地块时置空
  -- 作物种植快照（种植时从配置写入，不随配置热更漂移）
  crop_id                 VARCHAR(64)  NULL,
  crop_config_version     INT          NULL,
  plot_state              TINYINT      NOT NULL DEFAULT 0,  -- 0:empty 1:growing 2:mature 3:withered
  planted_at              DATETIME     NULL,
  mature_at               DATETIME     NULL,
  wither_at               DATETIME     NULL,
  base_yield              INT          NULL,
  remaining_yield         INT          NULL,
  harvest_gold_per_yield  INT          NULL,
  harvest_exp             INT          NULL,
  max_steal_count         INT          NULL,
  max_steal_ratio_bp      INT          NULL,   -- 基点值，10% = 1000
  steal_ratio_per_time_bp INT          NULL,
  fertilizer_count        INT          NOT NULL DEFAULT 0,
  harvest_request_id      VARCHAR(64)  NULL,   -- 防重复收获
  version                 BIGINT       NOT NULL DEFAULT 0,
  updated_at              DATETIME     NOT NULL,
  PRIMARY KEY (player_id, plot_index),
  UNIQUE KEY uk_plot_instance (plot_instance_id)
);
```

> **设计要点**
> - `plot_state` 只记录最后一次持久化状态，读写时仍以 `mature_at`、`wither_at` 懒推导实际状态。
> - 结算相关字段（`harvest_gold_per_yield` 等）在种植时快照写入，保证配置热更只影响新种植。
> - 比例统一使用基点值（basis point），例如 10% 存为 `1000`，避免浮点误差。
> - `plot_instance_id` 用于区分同一块地的不同种植周期，施肥、偷菜、流水、Outbox 引用都应绑定到它，避免旧作物记录影响新作物。

### 4.6 施肥记录

```sql
CREATE TABLE plot_fertilizer_record (
  record_id        BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  player_id        BIGINT      NOT NULL,
  plot_index       INT         NOT NULL,
  plot_instance_id VARCHAR(64) NOT NULL,
  item_id          VARCHAR(64) NOT NULL,
  request_id       VARCHAR(64) NOT NULL,
  reduce_secs      INT         NOT NULL,
  created_at       DATETIME    NOT NULL,
  UNIQUE KEY uk_fertilizer_req (player_id, request_id),
  KEY idx_plot_instance (plot_instance_id),
  KEY idx_plot (player_id, plot_index)
);
```

### 4.7 偷菜记录

```sql
CREATE TABLE plot_steal_record (
  steal_id         BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  owner_player_id  BIGINT      NOT NULL,
  plot_index       INT         NOT NULL,
  plot_instance_id VARCHAR(64) NOT NULL,
  thief_player_id  BIGINT      NOT NULL,
  action_date      DATE        NOT NULL,
  stolen_yield     INT         NOT NULL,
  request_id       VARCHAR(64) NOT NULL,
  created_at       DATETIME    NOT NULL,
  UNIQUE KEY uk_steal_req (thief_player_id, request_id),
  UNIQUE KEY uk_steal_once_per_plot (plot_instance_id, thief_player_id),
  KEY idx_plot_instance (plot_instance_id),
  KEY idx_plot_steal (owner_player_id, plot_index),
  KEY idx_thief_date (thief_player_id, action_date)
);
```

### 4.8 玩家每日计数

```sql
-- 偷菜者每日总次数
CREATE TABLE player_daily_counter (
  player_id         BIGINT  NOT NULL,
  action_date       DATE    NOT NULL,
  steal_total_count INT     NOT NULL DEFAULT 0,
  updated_at        DATETIME NOT NULL,
  PRIMARY KEY (player_id, action_date)
);

-- 对指定好友的每日偷菜次数
CREATE TABLE player_friend_daily_counter (
  player_id        BIGINT  NOT NULL,
  target_player_id BIGINT  NOT NULL,
  action_date      DATE    NOT NULL,
  steal_count      INT     NOT NULL DEFAULT 0,
  updated_at       DATETIME NOT NULL,
  PRIMARY KEY (player_id, target_player_id, action_date)
);
```

### 4.9 好友关系

```sql
CREATE TABLE friend_edge (
  player_low_id   BIGINT   NOT NULL,
  player_high_id  BIGINT   NOT NULL,
  status          TINYINT  NOT NULL,   -- 0:pending 1:active 2:deleted
  requested_by    BIGINT   NOT NULL,
  created_at      DATETIME NOT NULL,
  accepted_at     DATETIME NULL,
  PRIMARY KEY (player_low_id, player_high_id)
);
```

> **设计要点**：一对好友只保留一条规范化边（low_id < high_id），查询时按双向展开，减少写入冗余。

### 4.10 邮件与附件

```sql
CREATE TABLE player_mail (
  mail_id         BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
  owner_player_id BIGINT       NOT NULL,
  mail_type       VARCHAR(32)  NOT NULL,  -- system / player / reward
  source_type     VARCHAR(32)  NULL,      -- weekly_reward / ops_grant 等
  source_id       VARCHAR(64)  NULL,
  title           VARCHAR(128) NOT NULL,
  content         TEXT         NOT NULL,
  sender_id       VARCHAR(64)  NOT NULL DEFAULT 'system',
  is_read         TINYINT      NOT NULL DEFAULT 0,
  is_claimed      TINYINT      NOT NULL DEFAULT 0,
  expire_at       DATETIME     NOT NULL,
  created_at      DATETIME     NOT NULL,
  UNIQUE KEY uk_mail_source (owner_player_id, source_type, source_id),
  KEY idx_owner (owner_player_id, expire_at)
);

CREATE TABLE player_mail_attachment (
  mail_id   BIGINT      NOT NULL,
  item_type VARCHAR(16) NOT NULL,   -- gold / item
  item_id   VARCHAR(64) NOT NULL,
  quantity  BIGINT      NOT NULL,
  PRIMARY KEY (mail_id, item_type, item_id)
);
```

### 4.11 排行榜赛季

```sql
CREATE TABLE leaderboard_season (
  season_id    BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_type  VARCHAR(32)  NOT NULL,  -- weekly_steal / weekly_exp 等
  period_key   VARCHAR(32)  NOT NULL,  -- 2026W19
  start_at     DATETIME     NOT NULL,
  end_at       DATETIME     NOT NULL,
  status       TINYINT      NOT NULL,  -- 0:running 1:closing 2:settled
  settled_at   DATETIME     NULL,
  UNIQUE KEY uk_season (season_type, period_key)
);

CREATE TABLE leaderboard_snapshot (
  snapshot_id  BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_id    BIGINT      NOT NULL,
  player_id    BIGINT      NOT NULL,
  rank_no      INT         NOT NULL,
  score        BIGINT      NOT NULL,
  created_at   DATETIME    NOT NULL,
  UNIQUE KEY uk_snapshot_player (season_id, player_id),
  UNIQUE KEY uk_snapshot_rank (season_id, rank_no),
  KEY idx_season_rank (season_id, rank_no)
);
```

### 4.12 周期奖励

```sql
CREATE TABLE season_reward (
  reward_id      BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  season_id      BIGINT      NOT NULL,
  player_id      BIGINT      NOT NULL,
  rank_no        INT         NOT NULL,
  mail_sent      TINYINT     NOT NULL DEFAULT 0,
  mail_id        BIGINT      NULL,
  physical_status VARCHAR(32) NULL,      -- null / pending_address / confirmed
  created_at     DATETIME    NOT NULL,
  UNIQUE KEY uk_season_player (season_id, player_id)
);
```

### 4.13 幂等请求与 Outbox

```sql
-- 幂等请求记录
CREATE TABLE idempotency_request (
  player_id     BIGINT       NOT NULL,
  action        VARCHAR(32)  NOT NULL,
  request_id    VARCHAR(64)  NOT NULL,
  status        TINYINT      NOT NULL,  -- 0:pending 1:success 2:failed
  response_body JSON         NULL,
  created_at    DATETIME     NOT NULL,
  updated_at    DATETIME     NOT NULL,
  PRIMARY KEY (player_id, action, request_id)
);

-- Outbox 事件表（与主业务同事务写入）
CREATE TABLE outbox_event (
  event_id       BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
  aggregate_type VARCHAR(32) NOT NULL,   -- farm / wallet / mail 等
  aggregate_id   VARCHAR(64) NOT NULL,
  event_type     VARCHAR(64) NOT NULL,   -- FarmHarvested / StealCompleted 等
  payload        JSON        NOT NULL,
  status         TINYINT     NOT NULL DEFAULT 0,  -- 0:pending 1:done 2:failed
  available_at   DATETIME    NOT NULL,
  locked_by      VARCHAR(64) NULL,
  locked_until   DATETIME    NULL,
  retry_count    INT         NOT NULL DEFAULT 0,
  last_error     TEXT        NULL,
  created_at     DATETIME    NOT NULL,
  updated_at     DATETIME    NOT NULL,
  KEY idx_outbox_status (status, available_at),
  KEY idx_outbox_lock (locked_until)
);
```

---

## 5. 核心玩法规则

### 5.1 作物生命周期

地块状态（懒计算，不依赖定时器）：

| 状态 | 说明 |
|---|---|
| `empty` (0) | 空地，可种植 |
| `growing` (1) | 生长中 |
| `mature` (2) | 已成熟，可收获，可被偷 |
| `withered` (3) | 已枯萎，只能清理 |

状态推导公式（读取或操作时实时计算）：

```
now < mature_at              => growing
mature_at <= now < wither_at => mature
now >= wither_at             => withered
```

状态流转：

```
empty -> growing -> mature -> [harvested] -> empty
                           -> withered -> [cleared] -> empty
```

### 5.2 种植规则

事务内完成：

1. 校验地块属于自己且当前为 `empty`。
2. 锁定对应 `player_item(seed_xxx)` 行（`SELECT ... FOR UPDATE`）。
3. 校验种子数量足够、作物已解锁。
4. 生成新的 `plot_instance_id`。
5. 从配置中心读取作物配置，将结算关键字段**快照写入地块**。
6. 扣除种子、写物品流水。
7. 写幂等记录、写 Outbox 事件。

### 5.3 施肥规则

事务内完成：

1. 锁定地块行和化肥物品行。
2. 校验地块当前为 `growing`。
3. 校验已施肥次数（`fertilizer_count`）未超配置上限。
4. 扣除化肥。
5. 更新 `mature_at`、`wither_at`，最小不早于 `NOW()`（施肥后已成熟则展示为 `mature`，不允许倒退到过去时间）。
6. 写 `plot_fertilizer_record`，记录当前 `plot_instance_id`。
7. 写物品流水、幂等记录、Outbox。

### 5.4 收获规则

事务内完成：

1. 锁定地块行（`SELECT ... FOR UPDATE`）。
2. 懒计算状态，确认已成熟且未被收获（`harvest_request_id IS NULL`）。
3. 按 `remaining_yield` 计算金币和经验。
4. 锁定 `player_wallet` 与 `player_progression`。
5. 更新金币、经验、等级（如达到升级条件）。
6. 写 `harvest_request_id`，写金币流水、幂等记录、Outbox。
7. 清空地块，并将 `plot_instance_id`、作物快照字段置空。

> 重复收获同一地块：第二次请求读到 `harvest_request_id` 不为 null 直接幂等返回，不重复发奖。

### 5.5 偷菜规则

事务内完成：

1. 校验双方是好友（通过 Redis Set 或 MySQL 查询）。
2. 锁定目标地块行。
3. 懒计算地块状态，确认为 `mature`。
4. 锁定偷菜者 `player_daily_counter`、`player_friend_daily_counter`。
5. 校验：日总偷菜次数、对同一好友当日次数、当前 `plot_instance_id` 的可偷次数（`plot_steal_record` 计数）、可偷剩余产量 > 0。
6. 根据 `remaining_yield` 和地块快照规则（`steal_ratio_per_time_bp`）计算本次偷取量。
7. 锁定偷菜者 `player_wallet`。
8. 扣减地块 `remaining_yield`，增加偷菜者金币。
9. 写偷菜记录，记录当前 `plot_instance_id`。
10. 写金币流水、幂等记录、Outbox。

偷菜默认规则（由配置决定）：

| 规则 | 默认值 |
|---|---|
| 每块地最多被偷次数 | 3 次 |
| 每次偷取比例 | 原始产量的 10%（1000 bp） |
| 单块地最多被偷总比例 | 30%（3000 bp） |
| 同一好友每日最多偷 | 2 次 |
| 每日总偷菜次数 | 由等级配置决定 |

### 5.6 枯萎规则

MVP 采用最简规则：

- 枯萎后不可再被偷。
- 枯萎后只能清理，不给低保收益（简化结算复杂度）。
- `wither_at = planted_at + grow_seconds + wither_seconds`。

---

## 6. 一致性与并发设计

### 6.1 基本原则

- 玩家强资产（金币、道具）以 MySQL 为唯一权威源。
- Redis 是缓存、排行榜投影、限流加速，所有数据必须可从 MySQL 重建。
- 所有重要写操作携带 `request_id`。
- 所有资产变化写流水（`wallet_ledger`、`item_ledger`）。
- 所有关键写操作先检查幂等表，已成功则直接返回缓存结果。

### 6.2 事务边界（MVP 单库）

MVP 阶段不做跨库分布式事务，所有强一致写操作在 MySQL 单事务内完成：

| 操作 | 事务内写入 |
|---|---|
| 种植 | 扣 player_item + 更新 farm_plot + item_ledger + idempotency + outbox |
| 施肥 | 扣 player_item + 更新 farm_plot + item_ledger + idempotency + outbox |
| 收获 | 清空 farm_plot + 加 player_wallet + 加 progression + wallet_ledger + idempotency + outbox |
| 偷菜 | 扣 farm_plot.remaining_yield + 加 player_wallet + 写 steal_record + daily_counter + wallet_ledger + idempotency + outbox |
| 邮件领取 | 标记 mail.is_claimed + 加 player_wallet/item + 写流水 + idempotency + outbox |

### 6.3 Outbox 模式（必须从第一天开始）

不使用"主事务成功后顺手写 Redis"的最佳努力模式。

正确流程：

```
1. API Server：主事务写业务数据 + 同事务写 outbox_event
2. Background Worker：轮询 outbox_event（status=pending）
3. Worker 处理：更新 Redis 榜单 / 发通知 / 统计投影
4. Worker 处理成功：标记 outbox_event status=done
```

好处：即使 API 进程在事务提交后立刻崩溃，后续投影也不会永久丢失。

### 6.4 幂等设计

客户端每次关键写操作携带 `requestId`，服务端使用 `(player_id, action, request_id)` 三元组唯一键：

需要 `requestId` 的操作：`plant`、`fertilize`、`harvest`、`steal`、`clear_withered`、`mail_claim`、`reward_claim`、`purchase`。

处理流程：

```
1. 检查 idempotency_request 是否已有相同 key
2. 已成功 -> 直接返回缓存响应
3. 已 pending -> 返回“请求处理中”，客户端稍后重试
4. 未处理 -> 在事务内插入 pending 记录并执行业务逻辑
5. 成功 -> 同事务更新 idempotency_request(status=success, response_body=...)
6. 失败 -> 回滚，客户端重试
```

> `response_body` 允许为空，是为了支持 pending 占位；只有成功请求必须保存完整响应。

### 6.5 Outbox Worker 并发消费

Worker 可以多实例部署，但同一事件只能被一个 Worker 领取。

推荐领取方式：

```
1. 查询 status=pending、available_at<=NOW()、且未被锁定或锁已过期的事件
2. 使用 SELECT ... FOR UPDATE SKIP LOCKED 或原子 UPDATE 写入 locked_by、locked_until
3. 处理成功 -> status=done，清空锁
4. 处理失败 -> retry_count+1，写 last_error，并根据重试次数推迟 available_at
5. 超过最大重试次数 -> status=failed，等待补偿扫描或人工处理
```

---

## 7. API 设计

### 7.1 鉴权原则

- 当前玩家 ID 从 JWT/session 中解析，不允许客户端随意传自己的 `playerId`。
- 访问好友或他人资源时使用 `targetPlayerId`。
- 管理后台接口必须独立鉴权，限制内网或白名单访问。

### 7.2 Auth

```
POST /api/auth/login
POST /api/auth/logout
GET  /api/auth/session
```

### 7.3 Farm

```
GET  /api/farm/me
GET  /api/farm/visit/{targetPlayerId}
POST /api/farm/plant
POST /api/farm/fertilize
POST /api/farm/harvest
POST /api/farm/steal
POST /api/farm/clear-withered
```

示例：种植请求体

```json
{
  "requestId": "req_20260508_001",
  "plotIndex": 0,
  "cropId": "crop_carrot",
  "fertilizerItemId": null
}
```

示例：偷菜请求体

```json
{
  "requestId": "req_20260508_002",
  "targetPlayerId": 10002,
  "plotIndex": 1
}
```

### 7.4 Inventory（背包）

```
GET /api/inventory
```

背包增减不暴露给客户端，由玩法、邮件、商城等服务内部触发。

### 7.5 Friend（好友）

```
POST   /api/friends/requests
GET    /api/friends/requests
POST   /api/friends/requests/{requestId}/accept
POST   /api/friends/requests/{requestId}/reject
GET    /api/friends
DELETE /api/friends/{friendPlayerId}
```

### 7.6 Mail（邮件）

```
GET    /api/mails
GET    /api/mails/{mailId}
POST   /api/mails/{mailId}/claim
DELETE /api/mails/{mailId}
GET    /api/announcements
```

### 7.7 Leaderboard（排行榜）

```
GET  /api/leaderboards/{type}?page=1&pageSize=20
GET  /api/leaderboards/{type}/me
GET  /api/rewards
POST /api/rewards/{rewardId}/claim-address
```

### 7.8 Admin（管理后台）

Admin 接口独立鉴权，限制内网或 IP 白名单：

```
POST /admin/config/reload
POST /admin/announcements
POST /admin/mails/broadcast
GET  /admin/players/{playerId}
GET  /admin/rewards/physical
POST /admin/leaderboards/settle
```

### 7.9 MVP 后期可补充的批量接口

```
POST /api/farm/harvest-all
POST /api/farm/clear-all-withered
```

MVP 可先不做，但数据模型需预留批量处理能力。

---

## 8. Redis 设计

| Key | 类型 | 说明 |
|---|---|---|
| `session:{tokenId}` | String | 登录会话 |
| `player:brief:{playerId}` | Hash | 昵称、头像、等级（展示用缓存） |
| `friend:list:{playerId}` | Set | 好友 ID 集合（偷菜前校验） |
| `lb:level:all` | ZSET | 等级榜 |
| `lb:harvest:all` | ZSET | 累计收获收益榜 |
| `lb:steal:week:{period}` | ZSET | 周偷菜收益榜 |
| `lb:exp:week:{period}` | ZSET | 周经验榜 |
| `ratelimit:{playerId}:{action}` | String | 限流计数 |

约束：

- Redis 任何数据都必须可从 MySQL + Outbox 完整重建。
- Redis 不保存唯一不可恢复的业务事实。
- 排行榜使用 ZSET，偷菜前好友校验使用 Set（`SISMEMBER`）。

---

## 9. 配置设计

配置先用本地 YAML + 版本号，满足两个核心规则：

1. **配置只对未来新创建对象生效。**
2. **对象进入结算生命周期后，关键参数快照写入业务表。**

### 9.1 作物配置

```yaml
version: 1
crops:
  crop_carrot:
    name: "胡萝卜"
    seedItemId: "seed_carrot"
    unlockLevel: 1
    growSeconds: 7200
    witherSeconds: 14400
    baseYield: 100
    harvestGoldPerYield: 1
    harvestExp: 30
    maxStealCount: 3
    maxStealRatioBp: 3000      # 30%
    stealRatioPerTimeBp: 1000  # 10%
```

### 9.2 等级配置

```yaml
version: 1
levels:
  - level: 1
    expRequired: 0
    maxPlots: 6
    dailyStealLimit: 20
    maxFriends: 50
  - level: 2
    expRequired: 200
    maxPlots: 7
    dailyStealLimit: 22
    maxFriends: 60
  - level: 3
    expRequired: 500
    maxPlots: 8
    dailyStealLimit: 25
    maxFriends: 80
```

### 9.3 化肥配置

```yaml
version: 1
fertilizers:
  fert_quick:
    name: "速效化肥"
    reduceSeconds: 3600
    maxPerCrop: 2
  fert_super:
    name: "超级化肥"
    reduceSeconds: 7200
    maxPerCrop: 1
```

### 9.4 配置热更要求

- 配置必须有版本号。
- 热更前必须校验字段完整性和经济数值范围。
- 热更后只影响新种植，历史地块按已快照写入数据结算。
- 运营后台保留配置历史，支持回滚。

---

## 10. 排行榜设计

### 10.1 推荐榜单

| 榜单 | Redis Key | 是否推荐 | 说明 |
|---|---|---|---|
| 等级榜 | `lb:level:all` | 推荐 | 稳定、可解释 |
| 累计收获收益榜 | `lb:harvest:all` | 推荐 | 比当前余额更适合长期竞争 |
| 周偷菜收益榜 | `lb:steal:week:{period}` | 推荐 | 适合活动和周赛 |
| 周经验榜 | `lb:exp:week:{period}` | 推荐 | 体现活跃经营 |
| 当前金币榜 | — | 不推荐 | 可消费资源，竞争解释性差 |

### 10.2 赛季结算流程

1. 到达赛季结束时间，将 `leaderboard_season.status` 从 `running` 改为 `closing`。
2. Background Worker 停止接受该赛季新投影写入，边界后事件写入下一赛季。
3. 将当前赛季 Redis 榜单写入 `leaderboard_snapshot` 持久化表。
4. 从快照批量生成 `season_reward` 记录。
5. 给 Top N 玩家发奖励邮件（通过 mail 模块）。
6. Top 3 生成实物奖励待填地址记录。
7. 标记赛季 `status=settled`，记录 `settled_at`。

结算要求：

- 结算任务必须幂等（`uk_season_player` 唯一约束防止重复发奖）。
- 结算以快照为准，不直接反复读实时 Redis 榜。

---

## 11. 安全与反作弊

### 11.1 接口安全

- JWT/session 鉴权，Token 存 Redis，支持强制下线。
- 管理后台独立管理员账号和权限。
- 外部接口不得暴露任意加金币、加物品接口。
- 参数校验必须在服务端完成，客户端数据不可信。

### 11.2 限流

建议限流的操作（Redis 计数器）：

- 登录
- 种植
- 收获
- 施肥
- 偷菜
- 查看好友农场
- 邮件领取

### 11.3 风控指标

- 单玩家单位时间金币增长异常。
- 单玩家偷菜频率异常。
- 同 IP 多账号登录异常。
- 重复请求和失败重试异常。
- 背包数量负数或异常增长（流水对账触发告警）。

### 11.4 审计日志

以下操作必须记录审计日志：

- 管理后台发奖。
- 管理后台改配置。
- 管理后台查玩家。
- 管理后台补偿金币或物品。
- 排行榜手动结算。

---

## 12. 定时任务

| 调度 | 任务 | 说明 |
|---|---|---|
| 持续轮询（每 5 秒） | Outbox 事件消费 | 处理 pending 事件，推 Redis 投影和通知 |
| 每 5 分钟 | Outbox 补偿扫描 | 处理 failed 或超时 pending 事件 |
| 每天 03:00 | 邮件清理 | 删除过期且已领取或可删除邮件 |
| 每天 04:00 | 资产和排行榜对账 | 检查 Redis 与 MySQL 流水偏差，告警 |
| 每周日 23:59 | 周榜冻结和结算 | 生成快照与奖励，发邮件 |

> 偷菜每日计数不做凌晨全量重置，使用懒重置：操作时检查 `player_daily_counter.action_date` 是否为今日，不是则视为 0 并覆盖。

---

## 13. 测试策略

### 13.1 必做单元测试

- 作物状态懒推导（`growing / mature / withered`）。
- 偷菜数量计算（基点值转换、剩余产量上限）。
- 升级经验计算。
- 配置快照映射（种植时字段写入验证）。

### 13.2 必做集成测试

- 种植事务成功与回滚。
- 收获幂等（重复请求不重复发奖）。
- 邮件附件领取幂等。
- 配置热更后旧地块字段不漂移。

### 13.3 必做并发测试

- 20 个请求同时偷同一块地，`remaining_yield` 不超发。
- 主人收获与好友偷菜并发，结算不冲突。
- 10 个重复收获请求同时命中同一地块，只发一次奖。

### 13.4 必做结算测试

- 赛季冻结边界（closing 前后事件路由）。
- 重复触发结算不重复发奖。
- Redis 榜单清空后可从 MySQL + Outbox 重建。

---

## 14. 目录结构

```
farmgame/
├── cmd/
│   ├── server/
│   │   └── main.go          # API Server 入口
│   └── worker/
│       └── main.go          # Background Worker 入口（Outbox 消费）
├── internal/
│   ├── auth/
│   ├── profile/
│   ├── progression/
│   ├── wallet/
│   ├── inventory/
│   ├── farm/
│   ├── social/
│   ├── mail/
│   ├── rank/
│   ├── ops/                 # 管理后台
│   ├── config/              # 配置加载与热更
│   ├── middleware/          # 鉴权、限流、日志
│   └── platform/
│       ├── mysql/
│       ├── redis/
│       └── logger/
├── pkg/
│   ├── errcode/
│   ├── idempotency/
│   └── timeutil/
├── configs/
│   ├── crops.yaml
│   ├── farm_levels.yaml
│   └── fertilizers.yaml
├── migrations/              # golang-migrate SQL 文件
│   ├── 001_init_player.sql
│   ├── 002_init_farm.sql
│   └── ...
├── deployments/
│   ├── Dockerfile
│   └── docker-compose.yaml
├── scripts/
├── docs/
├── go.mod
└── README.md
```

未来服务化时再演进：

```
cmd/
  gateway/
  game/
  player/
  wallet/
  inventory/
  social/
  mail/
  leaderboard/
api/
  proto/
```

---

## 15. 开发规划

### 15.0 开发前修正

以下修正必须在第一批 migration 中落地，避免阶段 2 以后返工：

- `farm_plot` 增加 `plot_instance_id`，种植时生成，清空地块时置空。
- `plot_fertilizer_record`、`plot_steal_record` 记录 `plot_instance_id`。
- `idempotency_request.response_body` 允许为空，用于 pending 占位。
- `outbox_event` 增加锁定、重试和错误字段，支持多 Worker 消费。
- `leaderboard_snapshot` 增加按玩家和名次的唯一约束。
- `season_reward` 增加 `mail_id`，奖励邮件发放必须可去重。

---

### 阶段 0：项目脚手架

目标：让服务能启动，具备基础工程能力。

任务：

- 初始化 Go 项目，建立 `cmd/server` 和 `cmd/worker` 两个入口。
- 接入 HTTP 框架 Gin。
- 接入配置加载（YAML）。
- 接入 MySQL（sqlx），接入 golang-migrate。
- 接入 Redis（go-redis）。
- 定义统一响应格式和错误码。
- 增加健康检查接口 `GET /healthz`。
- 提供 Docker Compose（包含 MySQL、Redis、API Server、Worker）。
- 写入第一批 migration，覆盖阶段 0-2 必需表。
- 建立基础事务封装：`WithTx(ctx, fn)`。
- 建立 Outbox repository 骨架，暂不投影排行榜。

验收：

- `GET /healthz` 返回正常。
- 本地一条命令能启动 API、Worker、MySQL、Redis。
- Migration 能正确执行所有建表 SQL。
- `go test ./...` 通过。
- Worker 能启动并轮询 Outbox，空队列不报错。

---

### 阶段 1：登录与玩家初始化

目标：玩家能进入游戏。

任务：

- 实现开发环境 mock 登录（直接用 playerId 换 token）。
- 预留微信小程序登录接口（`code2session`）。
- 首次登录时初始化 `player_profile`、`player_progression`、`player_wallet`。
- 初始化默认地块（`farm_plot` × N 行）。
- 发放初始种子（`player_item`）和金币（`player_wallet`）。
- JWT/session 鉴权中间件。
- 增加农场查询和背包查询，便于验证初始化结果。

验收：

- 新玩家登录后自动拥有农场、背包、初始地块。
- 再次登录不会重复初始化资产（幂等）。
- 未登录请求受鉴权中间件拦截。
- 登录后可查询 `GET /api/farm/me` 和 `GET /api/inventory`。
- 初始化事务失败时不产生半截资产。

---

### 阶段 2：农场核心闭环

目标：完成单人种植、成熟、收获、升级。

任务：

- 作物配置和等级配置加载。
- 种植接口（含配置快照写入和 `plot_instance_id` 生成）。
- 农场查询接口（含懒计算状态）。
- 收获接口（含金币、经验结算）。
- 升级逻辑（经验达到阈值自动升级，解锁地块）。
- 金币流水写入。
- 幂等请求处理（以收获为范例）。
- Outbox Worker 基础框架（事件消费骨架，初期可只打日志并标记 done）。
- 单元测试覆盖作物状态推导、收益计算、升级计算。

验收：

- 玩家可以种植、等待成熟、收获，获得金币经验。
- 重复点击收获不会重复发奖。
- 金币和背包不会出现负数。
- 经验升级后地块解锁数量正确增加。
- 种植后配置热更不会影响旧地块已写入的结算快照。
- 同一个 `requestId` 重试返回同一响应，不重复写流水。
- 不同 `requestId` 收获已清空地块返回业务失败，不发奖。

---

### 阶段 3：背包与化肥

目标：完善道具消耗和加速机制。

任务：

- 背包查询接口。
- 化肥配置加载。
- 施肥接口（含地块快照 `mature_at` 更新）。
- 物品流水写入。
- 背包扣减校验（数量不足时拒绝）。

验收：

- 施肥后成熟时间正确缩短，不早于当前时间。
- 化肥数量正确扣除，超过上限被拒绝。
- 物品流水可追溯扣减原因。

---

### 阶段 4：好友与偷菜

目标：完成社交核心玩法。

任务：

- 好友申请、接受、拒绝接口。
- 好友列表（MySQL 查询 + Redis Set 缓存）。
- 查看好友农场接口。
- 偷菜接口（含所有限制校验和并发锁）。
- 偷菜每日计数（懒重置）。
- 偷菜并发集成测试。

验收：

- 只能偷好友，非好友被拒绝。
- 20 个请求同时偷同一块地，`remaining_yield` 不超发。
- 主人收获时按剩余产量结算（偷菜后减少的部分不补偿）。
- 每日偷菜次数超限后被拒绝。

---

### 阶段 5：邮件、公告、奖励

目标：具备基础运营能力。

任务：

- 邮件列表、详情接口。
- 邮件附件领取接口（含幂等、物品/金币发放）。
- 公告列表接口（按发布时间和过期时间过滤）。
- 系统奖励邮件发放（管理后台触发）。
- 邮件清理定时任务。
- 审计日志骨架。

验收：

- 附件只能领取一次，重复领取幂等返回。
- 领取失败可重试。
- 公告按发布和过期时间正确展示。

---

### 阶段 6：排行榜与赛季结算

目标：增加竞争与周榜奖励。

任务：

- Outbox Worker 消费事件，投影更新 Redis ZSET 榜单。
- 等级榜、累计收获榜、周偷菜榜、周经验榜。
- 我的排名查询接口。
- 赛季表 + 周榜快照写入。
- 周榜结算（快照 → 奖励 → 发邮件）。
- 赛季结算幂等（重复触发不重复发奖）。
- Redis 榜单可从 MySQL Outbox 重建的脚本。

验收：

- 排名可正确查询。
- 周榜结算不重复发奖。
- 清空 Redis 后可从 MySQL 重建榜单。

---

### 阶段 7：管理后台接口

目标：支持运营和客服。

任务：

- 管理员登录与鉴权（独立于玩家鉴权）。
- 玩家查询（金币、背包、地块状态）。
- 公告管理（发布、撤销）。
- 邮件群发。
- 配置热重载（触发内存配置重新加载）。
- 实物奖励地址导出。
- 所有管理操作写审计日志。

验收：

- 后台接口和玩家接口权限完全隔离。
- 所有敏感操作有可追溯审计日志。

---

### 阶段 8：稳定性与上线准备

目标：上线前把风险降下来。

任务：

- 压测种植、收获、偷菜核心接口（目标 P99 < 100ms）。
- 并发一致性测试（偷菜超发、重复收获）。
- 资产对账定时任务（wallet_ledger 余额 vs player_wallet.gold）。
- Prometheus + Grafana 监控（QPS、延迟、错误率、MySQL 慢查询）。
- 限流和基础风控规则。
- MySQL 备份与恢复方案验证。
- CI/CD 流水线（lint、test、build、docker push）。

验收：

- 核心接口 P99 达到目标。
- 并发偷菜无超发，资产无负数。
- 资产流水和玩家余额可对账，有偏差时自动告警。
- 服务异常后可从备份恢复。

---

### 阶段 9（可选）：服务化拆分

目标：按业务压力和团队规模拆分微服务。

拆分原则：

- 先把领域所有权切干净，再拆物理服务。
- 拆分顺序：Game（核心玩法）→ Player → Wallet → Inventory → Social → Mail → Leaderboard。
- 引入 gRPC 内部通信、API Gateway、Kafka / Redis Stream。

---

## 16. 优先级建议

**第一优先级（MVP 核心）：**

- 登录初始化。
- Farm / Wallet / Inventory / Progression 四个领域。
- 种植、查询、收获。
- 金币和物品流水。
- Outbox 骨架 + 幂等请求。

**第二优先级（社交核心）：**

- 施肥。
- 升级与地块解锁。
- 好友关系。
- 偷菜与并发测试。

**第三优先级（运营支撑）：**

- 邮件与附件领取。
- 公告。
- 排行榜投影与赛季结算。
- 管理后台。

**第四优先级（稳定性与扩展）：**

- 对账任务。
- 高级风控。
- 大规模压测与自动扩容。
- 服务化拆分。

---

## 17. 下一步（阶段 0 启动清单）

第一轮迭代只做阶段 0 + 阶段 1，不急着写种植收获。先把工程、数据库、迁移、鉴权和初始化跑顺。

### 17.1 第一轮迭代范围

- 初始化 Go module。
- 建立 `cmd/server` 和 `cmd/worker`。
- 建立目录：`internal/auth`、`internal/profile`、`internal/progression`、`internal/wallet`、`internal/inventory`、`internal/farm`、`internal/platform/mysql`、`internal/platform/redis`、`internal/config`。
- 写 `deployments/docker-compose.yaml`，包含 MySQL 8、Redis、server、worker。
- 建立 `migrations/`，落地阶段 0-2 所需表。
- 接入 Gin、sqlx、go-redis、golang-migrate。
- 做 `GET /healthz`。
- 做 `POST /api/auth/login`、`POST /api/auth/logout`、`GET /api/auth/session`。
- 做鉴权中间件。
- 做首次登录初始化。
- 做 `GET /api/farm/me` 和 `GET /api/inventory`，用于验收初始化资产。

### 17.2 第一轮验收标准

- `docker compose up` 能启动 MySQL、Redis、server、worker。
- Migration 在空库执行成功。
- `GET /healthz` 返回正常。
- 新玩家 mock 登录后自动创建 profile、progression、wallet、farm_plot、player_item。
- 同一玩家重复登录不会重复发放初始金币和种子。
- 未登录访问 `GET /api/farm/me` 返回鉴权错误。
- 登录后访问 `GET /api/farm/me` 能看到初始地块。
- 登录后访问 `GET /api/inventory` 能看到初始种子。
- `go test ./...` 通过。

### 17.3 第二轮迭代范围

- 加载作物配置和等级配置。
- 实现 `POST /api/farm/plant`。
- 实现作物状态懒计算。
- 实现 `POST /api/farm/harvest`。
- 实现金币流水、经验升级、地块解锁。
- 实现收获幂等。
- 实现 Outbox 写入和 Worker 消费日志。

### 17.4 第二轮验收标准

- 空地可以种植，非空地不能重复种植。
- 种子不足不能种植。
- 未解锁作物不能种植。
- 成熟前不能收获。
- 成熟后收获增加金币和经验。
- 重复同一个 `requestId` 收获只返回同一结果。
- 使用新 `requestId` 收获已清空地块，返回业务失败且不发奖。
- 收获后 `wallet_ledger.balance_after` 与 `player_wallet.gold` 一致。
- Outbox 事件能被 Worker 消费并标记 `done`。
