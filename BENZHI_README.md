基于 Go 实现的船舶机舱自动化监控系统项目，一款船舶机舱监控服务，完成主机/辅机运行监测、滑油/冷却水温压监测、机舱报警与自动停车保护管理。

# ShipEngineRoomControl

ShipEngineRoomControl 是船舶机舱自动化监控服务。系统对主机、辅机进行运行监测，采集滑油压力、滑油温度与冷却水温度，联动自动停车保护与机舱报警，支持集控台备车启动、自动停车、复位与机旁操纵切换，并把机舱事件逐条写入运行记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 0.0.0.0:8090 -dir ./data
```

启动后访问 http://localhost:8090/ 打开集控台页面，健康检查位于 /healthz。

## 主要接口

- GET /healthz 服务健康检查
- GET /api/summary 机舱状态汇总
- POST /api/engine/start 主机备车启动
- POST /api/engine/stop 主机停车
- POST /api/protection/reset 保护复位
- POST /api/console/local 机旁操纵
- POST /api/console/auto 恢复集控

## 目录

- cmd/server 服务入口与 HTTP 接口
- internal/engine 主机运行控制
- internal/lube 滑油与冷却水监测
- internal/safety 自动停车保护
- internal/aux 辅机监测
- internal/alarm 机舱报警
- internal/record 机舱运行记录
- internal/event 事件总线
- internal/console 集控台
- web 集控台页面
