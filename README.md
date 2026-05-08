# FarmGame Server

社交农场游戏服务端，按 `farm-game-server-design-v3.md` 第一轮迭代实现。

## 本地运行

1. 确认 `configs/app.yaml` 中 MySQL 与 Redis 配置正确。
2. 执行迁移：

```powershell
go run ./cmd/migrate
```

3. 启动 API：

```powershell
go run ./cmd/server
```

4. 登录：

```powershell
curl -X POST http://127.0.0.1:8080/api/auth/login -H "Content-Type: application/json" -d "{\"playerId\":10001}"
```

5. 查询农场和背包：

```powershell
$token = "<login response token>"
Invoke-RestMethod -Uri http://127.0.0.1:8080/api/farm/me -Headers @{ Authorization = "Bearer $token" }
Invoke-RestMethod -Uri http://127.0.0.1:8080/api/inventory -Headers @{ Authorization = "Bearer $token" }
```

6. 种植和收获：

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8080/api/farm/plant -Headers @{ Authorization = "Bearer $token" } -ContentType "application/json" -Body '{"requestId":"plant_001","plotIndex":0,"cropId":"crop_carrot"}'
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8080/api/farm/harvest -Headers @{ Authorization = "Bearer $token" } -ContentType "application/json" -Body '{"requestId":"harvest_001","plotIndex":0}'
```

7. 施肥：

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8080/api/farm/fertilize -Headers @{ Authorization = "Bearer $token" } -ContentType "application/json" -Body '{"requestId":"fert_001","plotIndex":0,"fertilizerItemId":"fert_quick"}'
```
