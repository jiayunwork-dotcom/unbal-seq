# unbal-seq

unbal-seq 是一个三相不对称对称分量（sequence components）计算器。它接受三相相量（有效值与相角）输入，输出零序 V0、正序 V1、负序 V2，并支持从序量反变换回三相；同时提供单相接地（SLG）故障的序网计算：给定 Z1、Z2、Z0 与故障前正序电压，输出故障电流与故障相电压跌落。

## 构建 / 运行 / 测试

```text
go build ./...     # 编译
go run . -http :8080
go test ./...      # 测试
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
