# museum-curation-hub__012 Docker 交付说明

基于 Go 实现的馆藏策展工作流 Web API 服务，一款后端服务，处理馆藏档案登记、策展说明、同行复核和保存检查协同。

## 项目概览
- Museum Curation Hub is a Go HTTP service for curators to register digitized artifacts, attach descriptive notes, route items through peer review, and schedule preservation checks.
- Go module: `example.com/museum-curation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/curationhub
```

## Docker 构建

```bash
./build_benzhi_docker.sh museum-curation-hub__012-benzhi linux/amd64
docker run --rm -it museum-curation-hub__012-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18082`
