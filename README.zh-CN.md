# 印尼行政区 API

🌐 **语言：** [Bahasa Indonesia](README.md) · 中文 · [English](README.en.md)

一个轻量的印尼行政区 REST/JSON API，提供省、县/市、区（kecamatan）和邮政编码数据。支持 **获取（get）**、**列表（list）** 和 **校验（validate）** 接口。可以在任何语言中使用（Laravel、Node、Python、Go 或 curl）。

📘 **API 文档：** 启动服务后访问 `http://localhost:8080/docs`，或直接阅读 [`docs/openapi.yaml`](docs/openapi.yaml)（OpenAPI 3.0 格式，人和 AI 工具都容易读取）。

## 数据来源

主要数据来自 **[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code)** 仓库（`json/` 目录）：`province.json`、`regency.json`、`district.json`、`postal_code.json`。

该仓库导出的数据最初由 **cahya dsn** 整理（[github.com/cahyadsn](https://github.com/cahyadsn)），依据 2025 年内政部第 300.2.2-2138 号条例（Kepmendagri）。衷心感谢原作者。

> **许可说明：** 数据来源仓库没有被自动识别出许可证。商业使用前，请先查阅其使用条款。

数据已复制到 `internal/data/json/`，并通过 `go:embed` 嵌入可执行文件，因此服务运行时不需要数据库。

## 接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz` | 服务状态检查 |
| GET | `/v1/provinces` | 所有省 |
| GET | `/v1/provinces/{code}` | 省详情 |
| GET | `/v1/provinces/{code}/regencies` | 省下的县/市 |
| GET | `/v1/regencies?province_code=` | 县/市列表（可选过滤） |
| GET | `/v1/regencies/{code}` | 县/市详情 |
| GET | `/v1/regencies/{code}/districts` | 县/市下的区 |
| GET | `/v1/districts/{code}` | 区详情 |
| GET | `/v1/postal-codes/{postal_code}` | 某个邮政编码对应的地点 |
| POST | `/v1/validate/region` | 校验 省 → 县/市 → 区 的层级关系 |
| POST | `/v1/validate/postal-code` | 校验邮政编码，可选按区域过滤 |
| GET | `/docs` | 交互式文档 |
| GET | `/openapi.yaml` | OpenAPI 规范 |

### 响应格式

- 成功：`{"data": ...}`
- 失败：`{"error": {"code": "not_found", "message": "..."}}`，状态码 `404`、`400` 或 `500`
- `validate/*` 接口始终返回 `200`。校验结果在 `valid` 和 `errors` 字段中。

### 示例

```bash
# 邮政编码 -> 地点
curl http://localhost:8080/v1/postal-codes/10110

# 校验行政区层级
curl -X POST http://localhost:8080/v1/validate/region \
  -H 'Content-Type: application/json' \
  -d '{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}'

# 按省过滤校验邮政编码
curl -X POST http://localhost:8080/v1/validate/postal-code \
  -H 'Content-Type: application/json' \
  -d '{"postal_code":"10110","province_code":"31"}'
```

## 项目结构

```
main.go                  # 入口：配置、数据、HTTP 服务、优雅关闭
docs/
  openapi.yaml           # OpenAPI 规范（文档来源）
  index.html             # 在 /docs 提供的 Redoc 页面
  docs.go                # 将文档嵌入二进制文件
internal/
  config/                # 环境变量配置
  data/                  # 嵌入的 JSON 数据 + 内存索引
  service/               # 查询与校验逻辑
  httpapi/               # 路由、处理器与 HTTP 测试
Dockerfile
docker-compose.yml
Makefile
```

## 运行方法

### 前提条件

- Go 1.27+
- Docker 与 Docker Compose（用于容器部署）

### 1. 直接用 Go 运行

```bash
make run              # 默认端口 8080
PORT=9000 make run    # 修改端口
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

容器崩溃后以及重启电脑后会自动恢复（前提是 Docker 正在运行）。`docker-compose.yml` 中的资源限制：**内存 500 MB**，**1 个 CPU 核心**。

使用 `HOST_PORT` 修改主机端口：

```bash
HOST_PORT=6000 make deploy
```

### 4. 测试

```bash
make test
```

## 配置

| 变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | 容器/主机内的 HTTP 端口 |
| `HOST_PORT` | `8080` | 在主机上暴露的端口（compose） |
| `GOMEMLIMIT` | `400MiB` | compose 中设置的 Go 内存上限 |

## 许可证

本项目代码：请自行选择许可证。行政区数据遵循数据来源仓库及原始数据的条款。
