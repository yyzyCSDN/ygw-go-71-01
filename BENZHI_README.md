基于 Go 实现的温室环控与灌溉调度系统项目，一款农业设施控制服务，完成分区灌溉、环控设备启停、传感器校准、种植批次调度与季节切换。

# GreenhouseClimate

GreenhouseClimate 面向连栋温室，按种植区管理环控与灌溉：根据温度、湿度、
CO2 目标启停风机、湿帘、补光灯与天窗，按土壤湿度与蒸发量调度分区阀门，
定期校准传感器，按种植批次轮作更新灌溉方案，并在低温与缺墒时联动报警。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/greenhouse -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/status` 全站状态
- `POST /api/seasons` 切换季节
- `POST /api/zones/{id}/rotate` 种植区改种
- `POST /api/calibrate` 传感器校准
- `POST /api/irrigate` 手动触发一轮灌溉
- `POST /api/recover` 灌溉状态恢复

## 数据布局

数据目录包含 `zones/`、`sensors/`、`schedules/`、`commands/` 与
`snapshots/` 子目录，分别存放种植区、传感器、灌溉调度、指令与恢复快照。
