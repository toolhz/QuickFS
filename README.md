# QuickFS

一个简单、安全的文件共享服务，基于 Go 语言开发。

## 功能特性

- **RESTful API** - 清晰、规范的版本化接口设计
- **UUID 文件标识** - URL 安全的唯一文件标识符
- **SQLite 数据库** - 轻量级嵌入式文件元数据存储
- **实时文件监控** - 基于 fsnotify 的自动同步
- **结构化日志** - JSON 格式日志输出，支持 lumberjack 日志轮转
- **安全加固** - 限流、CORS、UUID 校验、路径遍历防护
- **优雅关闭** - 信号处理，确保数据一致性
- **跨平台支持** - 支持 Windows、Linux、macOS（包括 ARM 架构）

## 环境要求

- Go 1.21+
- SQLite（通过 modernc.org/sqlite 嵌入式使用）

## 快速开始

```bash
# 下载依赖
go mod download

# 运行服务
go run cmd/quickfs/main.go --config=configs/config.toml

# 或编译后运行
./build.bat
./bin/quickfs-windows-amd64.exe --config=configs/config.toml
```

## 配置说明

编辑 `configs/config.toml`:

```toml
[server]
host = "0.0.0.0"
port = 8080

[database]
path = "./data/quickfs.db"
max_open_conns = 5      # 最大打开连接数
max_idle_conns = 2      # 最大空闲连接数
conn_max_lifetime = "1h" # 连接最大生命周期

[share]
dir = "./share"          # 共享文件目录

[log]
level = "info"          # 日志级别: debug, info, warn, error
output_path = "./logs"   # 日志输出目录
encoder = "json"         # 编码器: json, console
caller = true            # 是否记录调用者信息
max_size = 100           # 单个日志文件最大大小(MB)
max_age = 7              # 日志保留天数
max_backups = 7          # 保留的日志备份数量
compress = true          # 是否压缩旧日志
```

### 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--config` | 配置文件路径 | configs/config.toml |
| `--share-dir` | 覆盖共享目录 | 空 |

## API 接口

### GET /api/v1/files

获取目录下的文件列表。

**请求参数：**
- `dir` (必填) - 目录名称

**响应示例：**
```json
{
  "data": [
    {
      "uuid": "550e8400-e29b-41d4-a716-446655440000",
      "name": "example.txt",
      "path": "datetime1/example.txt",
      "mime_type": "text/plain",
      "size": 1024
    }
  ]
}
```

**错误响应：**
```json
{
  "error": {
    "code": 1001,
    "message": "dir parameter is required"
  }
}
```

### GET /api/v1/files/:uuid

通过 UUID 下载文件。

**响应：** 二进制文件流，自动设置 Content-Type

## Docker 部署

```bash
# 构建镜像
docker build -t quickfs .

# 运行容器
docker run -p 8080:8080 \
  -v ./share:/app/share \
  -v ./data:/app/data \
  -v ./logs:/app/logs \
  quickfs
```

## 编译说明

### Windows

```bash
./build.bat
```

### Linux/macOS

```bash
chmod +x build.sh
./build.sh
```

编译输出：
- Windows (amd64)
- Linux (amd64, arm64)
- macOS (amd64, arm64)

## 运行测试

```bash
go test ./...
```

## 项目结构

```
quickfs/
├── cmd/quickfs/main.go          # 程序入口
├── configs/config.toml          # 配置文件
├── internal/
│   ├── config/                  # 配置加载与校验
│   ├── database/                # SQLite 数据访问层
│   ├── handler/                 # HTTP 处理器
│   ├── middleware/              # Gin 中间件（日志、CORS、限流）
│   ├── model/                   # 数据模型
│   └── service/                 # 业务逻辑（扫描、监控、MIME）
├── build.bat / build.sh         # 跨平台编译脚本
├── Dockerfile                   # Docker 配置
└── README.md
```

## 安全特性

1. **UUID 校验** - 所有 UUID 参数使用严格正则校验
2. **目录参数校验** - 拦截 `.`、`\\`、空字节、超长路径
3. **限流保护** - 每 IP 每分钟 100 请求（可配置）
4. **跨域配置** - 开发环境支持 localhost
5. **路径穿越防护** - 所有文件路径经过验证

## 配置校验（启动时）

程序启动时会校验：
- `share.dir` 必须存在且可读
- `database.path` 目录必须可写
- `server.port` 必须在 1-65535 范围内

## 文件监控

程序启动后会自动监控 `share.dir` 目录：
- **新建文件** - 自动入库
- **删除文件** - 自动从数据库移除记录
- **修改文件** - 自动更新（如未入库则新增）

## 许可证

MIT
