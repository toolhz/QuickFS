# QuickFS v1.0.5

一个简单、安全的文件管理与共享服务，基于 Go 语言开发，提供完整的 Web 界面和 RESTful API。

## 项目用途

QuickFS 是一个轻量级的文件管理系统，主要用于：

- **个人文件管理** - 在本地或服务器上管理和共享文件
- **团队文件协作** - 提供统一的文件存储和访问入口
- **文件编码查询** - 支持通过编码快速查找关联文件
- **安全文件共享** - 通过 UUID 生成安全的文件访问链接

## 功能特性

- **Web 管理界面** - 直观的文件管理界面，支持文件夹导航、文件上传下载
- **RESTful API** - 清晰、规范的版本化接口设计
- **UUID 文件标识** - URL 安全的唯一文件标识符
- **SQLite 数据库** - 轻量级嵌入式文件元数据存储
- **实时文件监控** - 基于 fsnotify 的自动同步
- **结构化日志** - JSON 格式日志输出，支持日志轮转
- **安全加固** - 限流、CORS、UUID 校验、路径遍历防护
- **用户认证** - 基于 JWT 的用户登录和权限管理
- **跨平台支持** - 支持 Windows、Linux、macOS（包括 ARM 架构）

## 环境要求

- Go 1.21+
- SQLite（通过 modernc.org/sqlite 嵌入式使用）

## 快速开始

### 方式一：直接运行

```bash
# 下载依赖
go mod download

# 运行服务
go run cmd/quickfs/main.go --config=configs/config.toml

# 访问服务
# 浏览器打开: http://localhost:8080
# 首次启动会自动创建管理员账户，初始密码会在启动日志中输出
# 请注意查看控制台日志中的 "default admin user created" 信息
```

### 方式二：编译后运行

```bash
# Windows
./build.bat
./bin/quickfs-windows-amd64.exe --config=configs/config.toml

# Linux/macOS
chmod +x build.sh
./build.sh
./bin/quickfs-linux-amd64 --config=configs/config.toml
```

### 方式三：Docker Compose

```bash
# 使用 docker-compose 启动
docker-compose up -d

# 访问服务: http://localhost:8080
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

## 安装与使用

### Windows

1. **下载源码或编译包**
   ```bash
   # 克隆项目
   git clone https://github.com/your-repo/quickfs.git
   cd quickfs
   ```

2. **编译**
   ```bash
   ./build.bat
   ```

3. **运行**
   ```bash
   ./bin/quickfs-windows-amd64.exe --config=configs/config.toml
   ```

4. **访问**
   - 打开浏览器访问: http://localhost:8080
   - 首次启动时请查看控制台日志获取初始密码

### Linux

1. **克隆项目**
   ```bash
   git clone https://github.com/your-repo/quickfs.git
   cd quickfs
   ```

2. **编译**
   ```bash
   chmod +x build.sh
   ./build.sh
   ```

3. **运行**
   ```bash
   # 前台运行
   ./bin/quickfs-linux-amd64 --config=configs/config.toml

   # 后台运行 (使用 systemd)
   sudo cp quickfs.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable quickfs
   sudo systemctl start quickfs
   ```

### macOS

1. **克隆项目**
   ```bash
   git clone https://github.com/your-repo/quickfs.git
   cd quickfs
   ```

2. **编译**
   ```bash
   chmod +x build.sh
   ./build.sh
   ```

3. **运行**
   ```bash
   ./bin/quickfs-darwin-amd64 --config=configs/config.toml
   ```

## Docker 部署

### 使用 Docker Compose（推荐）

创建 `docker-compose.yml` 文件，然后运行：

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

### 使用 Docker 命令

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

## Web 界面功能

1. **仪表盘** - 查看文件统计信息和最近上传的文件
2. **文件管理** - 浏览文件夹、查看文件详情、删除文件
3. **编码查询** - 通过编码快速查找关联文件
4. **文件上传** - 支持拖拽上传和点击上传
5. **用户管理** - 管理系统用户（管理员权限）
6. **系统设置** - 查看系统配置

## API 接口

### GET /api/v1/files

获取文件列表。

**请求参数：**
- `page` - 页码（默认 1）
- `limit` - 每页数量（默认 12）
- `folder_id` - 文件夹 ID（可选）
- `search` - 搜索关键词（可选）

**响应示例：**
```json
{
  "data": {
    "files": [
      {
        "uuid": "550e8400-e29b-41d4-a716-446655440000",
        "name": "example.txt",
        "mime_type": "text/plain",
        "size": 1024
      }
    ],
    "total": 100,
    "page": 1,
    "limit": 12
  }
}
```

### GET /api/v1/files/:uuid

通过 UUID 下载文件。

### POST /api/v1/upload

上传文件。

**请求：** `multipart/form-data`
- `file` - 文件
- `code` - 编码（可选）
- `folder_id` - 文件夹 ID（可选）

### POST /api/v1/auth/login

用户登录。

**请求：**
```json
{
  "username": "admin",
  "password": "admin"
}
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
├── data/                        # SQLite 数据库目录
├── internal/
│   ├── config/                  # 配置加载与校验
│   ├── database/                # SQLite 数据访问层
│   ├── handler/                 # HTTP 处理器
│   ├── middleware/              # Gin 中间件（日志、CORS、限流）
│   ├── model/                   # 数据模型
│   ├── repository/              # 数据仓库
│   └── service/                 # 业务逻辑（扫描、监控、MIME）
├── logs/                        # 日志目录
├── share/                       # 共享文件目录
├── web/static/                  # Web 前端静态文件
├── build.bat / build.sh         # 跨平台编译脚本
├── docker-compose.yml           # Docker Compose 配置
├── Dockerfile                   # Docker 配置
└── README.md
```

## 安全特性

1. **JWT 认证** - 基于 JSON Web Token 的用户认证
2. **UUID 校验** - 所有 UUID 参数使用严格正则校验
3. **目录参数校验** - 拦截 `.`、`\\`、空字节、超长路径
4. **限流保护** - 每 IP 每分钟 100 请求（可配置）
5. **跨域配置** - 开发环境支持 localhost
6. **路径穿越防护** - 所有文件路径经过验证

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