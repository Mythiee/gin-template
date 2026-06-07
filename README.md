# go-gin

基于 Gin 的 Go Web 示例项目，集成 MySQL、Redis、RabbitMQ、Zap 日志和数据库迁移。项目启动时会读取根目录下的 `app.yaml`，初始化基础组件，并自动执行 `migration/migrations` 中的数据库迁移。

## 运行环境

- Go 1.25.10 或与 `go.mod` 兼容的 Go 版本
- MySQL 5.7+/8.0+
- Redis 6+
- RabbitMQ 3.8+
- Windows、Linux、macOS 均可运行

## 项目启动方式

### 1. 准备配置文件

配置文件 `app.yaml` 不上传仓库，需要在项目根目录手动创建：

```yaml
app:
  port: ":9999"

mysql:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your_mysql_password
  db: go_web_test
  max_conn: 10
  max_idle: 5
  max_lifetime: 60s

redis:
  addr: 127.0.0.1:6379
  password: ""
  db: 0

logger:
  timezone: "UTC+8"
  offset: 28800
  path: "./logs/zap.log"

rabbitmq:
  host: 127.0.0.1
  username: guest
  password: guest
  port: 5672
```

配置说明：

| 配置项 | 说明 |
| --- | --- |
| `app.port` | Gin 服务监听端口，默认示例为 `:9999` |
| `mysql.*` | MySQL 连接信息，项目启动时会连接该数据库 |
| `mysql.max_conn` | MySQL 最大连接数 |
| `mysql.max_idle` | MySQL 最大空闲连接数 |
| `mysql.max_lifetime` | MySQL 连接最大生命周期，建议使用 `60s`、`1m` 这类时间格式 |
| `redis.*` | Redis 连接信息 |
| `logger.timezone` | 日志时间所属时区名称 |
| `logger.offset` | 日志时区偏移秒数，`UTC+8` 为 `28800` |
| `logger.path` | Zap 日志输出文件路径 |
| `rabbitmq.*` | RabbitMQ 连接信息 |

> 启动前请确认 `logger.path` 对应的目录存在，例如 `logs/`。

### 2. 准备数据库

先创建配置中指定的数据库，例如：

```sql
CREATE DATABASE go_web_test DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
```

项目启动时会自动执行内嵌迁移文件：

- `migration/migrations/000001_create_user_table.up.sql`
- `migration/migrations/000001_create_user_table.down.sql`

当前迁移会创建 `test_user` 表。

### 3. 安装依赖

```bash
go mod download
```

### 4. 本地运行

```bash
go run ./cmd
```

启动成功后访问：

```bash
curl http://localhost:9999/
curl http://localhost:9999/hello
```

需要鉴权的接口需要请求头 `Token: 123`：

```bash
curl -H "Token: 123" http://localhost:9999/api/user/1
```

RabbitMQ 发布消息接口：

```bash
curl -X POST http://localhost:9999/api/mq/publish \
  -H "Token: 123" \
  -H "Content-Type: application/json" \
  -d "{\"message\":\"hello rabbitmq\"}"
```

## 构建与 Docker

### 本地构建

```bash
go build -o main ./cmd
```

### Docker 构建

当前 `Dockerfile` 会复制已编译好的 `main` 文件，所以需要先在本地构建：

```bash
go build -o main ./cmd
docker build -t go-gin .
```

如果在 Windows 上构建 Linux 容器镜像，建议先交叉编译 Linux 可执行文件：

```powershell
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o main ./cmd
docker build -t go-gin .
```

运行容器时需要提供 `app.yaml`，并确保容器可以访问 MySQL、Redis、RabbitMQ：

```bash
docker run --rm -p 9999:9999 \
  -v "$PWD/app.yaml:/app/app.yaml" \
  -v "$PWD/logs:/app/logs" \
  go-gin
```

Windows PowerShell 示例：

```powershell
docker run --rm -p 9999:9999 `
  -v "${PWD}\app.yaml:/app/app.yaml" `
  -v "${PWD}\logs:/app/logs" `
  go-gin
```

## 接口说明

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| `GET` | `/` | 否 | 健康访问，返回 `Welcome!!!` |
| `GET` | `/hello` | 否 | 示例接口，返回 `hello world` |
| `GET` | `/api/user/:id` | 是 | 根据用户 ID 查询 `test_user` |
| `POST` | `/api/mq/publish` | 是 | 向 RabbitMQ 发布消息 |

鉴权方式：

```text
Token: 123
```

## 项目基础结构

```text
.
├── cmd/
│   └── main.go                  # 项目入口
├── internal/
│   ├── api/                     # HTTP 接口层
│   │   ├── mq.go
│   │   └── user.go
│   ├── config/                  # 基础组件配置
│   │   ├── db/                  # MySQL 初始化
│   │   ├── http/                # 统一响应结构
│   │   ├── logger/              # Zap 与 Gin 日志中间件
│   │   ├── rabbitmq/            # RabbitMQ 初始化、发布、消费
│   │   ├── redis/               # Redis 初始化
│   │   ├── router/              # Gin 路由与鉴权中间件
│   │   └── viper/               # 配置文件读取
│   ├── initialize/              # 应用启动初始化流程
│   ├── model/                   # 数据模型
│   └── service/                 # 业务逻辑层
├── migration/
│   ├── migration.go             # 数据库迁移封装
│   └── migrations/              # SQL 迁移文件
├── logs/                        # 日志目录，本地生成，不建议提交
├── app.yaml                     # 本地配置文件，不提交仓库
├── Dockerfile                   # Docker 镜像构建文件
├── go.mod
├── go.sum
└── README.md
```

## 启动流程

```text
cmd/main.go
  -> initialize.Init()
    -> 读取 app.yaml
    -> 初始化 Zap 日志
    -> 初始化 MySQL 并执行数据库迁移
    -> 初始化 Redis
    -> 初始化 RabbitMQ
    -> 启动 RabbitMQ 消费者
    -> 初始化 Gin 路由并监听 app.port
```

## 注意事项

- `app.yaml` 已在 `.gitignore` 中忽略，部署或本地运行时需要自行提供。
- `logs/` 已在 `.gitignore` 中忽略，运行前请确保日志目录存在。
- 当前鉴权中间件使用固定请求头 `Token: 123`，生产环境应替换为真实认证逻辑。
- RabbitMQ 当前使用的交换机、队列和 routing key 为 `test_exchange`、`test_queue`、`test_routing_key`。
