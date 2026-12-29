# 印尼行政区 API（gRPC）

🌐 **语言：** [Bahasa Indonesia](README.md) · 中文 · [English](README.en.md)

一个轻量的印尼行政区 gRPC 服务，提供省、县/市、区（kecamatan）和邮政编码数据。支持 **获取（get）**、**列表（list）** 和 **校验（validate）** 接口，可检查行政层级和邮政编码。

## 数据来源

主要数据来自 **[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code)** 仓库（`json/` 目录）：

- `province.json`（省）
- `regency.json`（县/市）
- `district.json`（区）
- `postal_code.json`（邮政编码）

该仓库导出的数据最初由 **cahya dsn** 整理（[github.com/cahyadsn](https://github.com/cahyadsn)），依据 2025 年内政部第 300.2.2-2138 号条例（Kepmendagri）。衷心感谢原作者。

> **许可说明：** 数据来源仓库没有被自动识别出许可证。商业使用前，请先查阅其使用条款。

JSON 文件已复制到 `internal/data/json/`，并通过 `go:embed` 嵌入到可执行文件中，因此服务运行时不需要数据库或外部文件。

## 功能

| 类别 | RPC | 说明 |
|---|---|---|
| 获取 | `GetProvince`、`GetRegency`、`GetDistrict` | 根据编码获取单个区域 |
| 获取 | `GetPostalCode` | 获取某个邮政编码对应的所有地点（区） |
| 列表 | `ListProvinces` | 所有省 |
| 列表 | `ListRegencies`、`ListDistricts` | 省/县市下的子区域（留空 = 全部） |
| 校验 | `ValidateRegion` | 检查 省 → 县/市 → 区 的层级关系 |
| 校验 | `ValidatePostalCode` | 检查 5 位格式、是否存在，以及是否符合区域过滤条件 |

错误规则：**Get** 接口返回 gRPC 状态错误（`NotFound`、`InvalidArgument`）。**Validate** 接口始终返回 `OK`，结果在 `valid` 和 `errors` 字段中。

## 项目结构

```
main.go                       # 入口：配置、数据、gRPC 服务、优雅关闭
proto/region/v1/region.proto  # gRPC 协议定义
internal/
  pb/region/v1/               # protoc 生成的代码（请勿手动修改）
  config/                     # 环境变量配置
  data/                       # 嵌入的 JSON + 内存索引
  service/                    # 接口实现 + 测试
  server/                     # gRPC 服务 + reflection
Dockerfile
docker-compose.yml
Makefile
```

## 运行方法

### 前提条件

- Go 1.27+
- `protoc` 及插件 `protoc-gen-go`、`protoc-gen-go-grpc`（仅在修改 `.proto` 时需要）
- Docker 与 Docker Compose（用于容器部署）
- [`grpcurl`](https://github.com/fullstorydev/grpcurl)（可选，用于测试接口）

### 1. 直接用 Go 运行

```bash
make run              # 默认端口 50051
PORT=50055 make run   # 修改端口
```

### 2. 编译二进制文件

```bash
make build            # 输出到 bin/indonesia-regions-api
./bin/indonesia-regions-api
```

### 3. 以服务方式部署（Docker）

```bash
make deploy           # 构建镜像并在后台运行
make status           # 查看状态
make logs             # 查看日志
make undeploy         # 停止
```

容器在崩溃后以及重启电脑后会自动恢复（前提是 Docker 正在运行）。`docker-compose.yml` 中的资源限制：**内存 500 MB**，**1 个 CPU 核心**。

使用 `HOST_PORT` 修改主机端口：

```bash
HOST_PORT=6000 make deploy
```

### 4. 重新生成 gRPC 代码

仅当 `proto/region/v1/region.proto` 变更时需要：

```bash
make proto
```

### 5. 测试

```bash
make test
```

### 6. 调用接口示例

```bash
# 邮政编码 -> 地点
grpcurl -plaintext -d '{"postal_code":"10110"}' localhost:50051 region.v1.RegionService/GetPostalCode

# 校验行政区层级
grpcurl -plaintext -d '{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}' \
  localhost:50051 region.v1.RegionService/ValidateRegion

# 按省过滤校验邮政编码
grpcurl -plaintext -d '{"postal_code":"10110","province_code":"31"}' \
  localhost:50051 region.v1.RegionService/ValidatePostalCode
```

已启用 reflection，可用 `grpcurl -plaintext localhost:50051 list` 查看服务列表。

## 配置

| 变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `50051` | 容器/主机内 gRPC 服务端口 |
| `HOST_PORT` | `50051` | 在主机上暴露的端口（compose） |
| `GOMEMLIMIT` | `400MiB` | compose 中设置的 Go 内存上限 |

## 许可证

本项目代码：请自行选择许可证。行政区数据遵循数据来源仓库及原始数据的条款。
