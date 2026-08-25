基于 Go 实现的 SkyTrack 天文台联控项目，一款面向夜间观测的设备编排服务，统一管理望远镜转台、穹顶、导星、仪器换装和恶劣天气安全收拢。

服务通过 HTTP 页面和 JSON API 呈现观测夜次与设备状态，并将运行事件持久化为本地 JSONL。启动后可访问 `/night`、`/mount`、`/dome` 和 `/instruments`。

构建与运行：

```bash
go build -mod=vendor -o skytrack ./cmd/skytrack
./skytrack
```

默认监听 `:8080`，数据写入 `./data`。可通过 `SKYTRACK_ADDRESS`、`SKYTRACK_DATA_DIR` 和 `SKYTRACK_SHUTDOWN_TIMEOUT` 调整运行参数。

容器镜像使用仓库根目录的 `benzhi.Dockerfile` 构建：

```bash
docker build -f benzhi.Dockerfile -t cry-123:local .
docker run --rm -p 8080:8080 cry-123:local
```
