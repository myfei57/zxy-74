基于 Go 实现的 SteelPickle 冷轧酸洗线焊机与张力控制平台项目，一款后端服务，完成带头对中、焊接、张力落盘、酸洗循环、烘干升温与焊缝跟踪的过程控制。

## 构建

项目使用 Go 1.23 模块构建，依赖已随仓库 vendor 离线保存：

go build -mod=vendor ./...

## 运行

启动服务并指定数据目录与前端目录：

go run -mod=vendor ./cmd/steelpickle -addr :8080 -data ./data -web ./web

启动后可访问控制台页面 http://localhost:8080/ 。

## API

服务提供以下 JSON 接口：

- GET /api/state 产线综合状态
- POST /api/weld/confirm 焊接并提速
- POST /api/weld/splice?pos= 新焊缝跟踪刷新
- POST /api/weld/alarm 焊机过流告警
- POST /api/weld/clear 告警复位
- POST /api/weld/release 联锁释放确认
- POST /api/tension/calibrate?gain= 张力增益标定
- POST /api/pump/start?level= 酸循环启动
- POST /api/dry/heat 烘干并换卷
- POST /api/exit/coil-change 换卷
- POST /api/stop 停机
- GET /api/audit 审计记录

## 前端

web 目录包含控制台页面，实时显示产线状态、告警列表与审计记录，并通过上述 API 下发操作指令。
