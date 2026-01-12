# ComeGO Backend Project

[![Go Version](https://img.shields.io/badge/Go-1.25-blue.svg)](https://golang.org/doc/devel/release.html#go1.25)
[![Gin](https://img.shields.io/badge/Gin-v1.10.1-green.svg)](https://github.com/gin-gonic/gin)
[![Gorm](https://img.shields.io/badge/Gorm-v1.31.1-red.svg)](https://gorm.io/)
[![Wire](https://img.shields.io/badge/Wire-v0.6-yellow.svg)](https://github.com/google/wire)

这是一个基于 **Go 1.25** 构建的现代化 Web 后端项目，项目集成了主流的 Go 生态组件，旨在提供一个高性能、易扩展、生产就绪的开发脚手架。

## 📚 核心特性

- **Web 框架**: 使用 [Gin](https://github.com/gin-gonic/gin) 作为 HTTP 引擎，高性能且轻量。
- **依赖注入**: 使用 [Google Wire](https://github.com/google/wire) 进行编译期依赖注入，降低模块耦合。
- **ORM**: 集成 [Gorm](https://gorm.io/)，支持 MySQL/PostgreSQL，配合 [Gorm Gen](https://gorm.io/gen/index.html) 实现类型安全的数据库操作。
- **缓存**: 内置 Redis 支持，封装了常用的缓存操作。
- **鉴权**: 基于 JWT (JSON Web Token) 的身份认证机制，支持 RBAC 权限控制。
- **文档**: 自动生成 Swagger API 文档。
- **工程化**: 包含 Makefile、Docker 构建支持、统一的错误处理和日志管理 (Zap)。

## 🛠️ 技术栈

- **Language**: Go 1.25+
- **Web Framework**: Gin
- **Database**: PostgreSQL / MySQL
- **Cache**: Redis
- **Dependency Injection**: Google Wire
- **Documentation**: Swagger (Swag)
- **Config**: Viper
- **Logger**: Zap

## 📂 目录结构

遵循标准 Go 项目布局 (Standard Go Project Layout)：

```text
├── app
│   └── api             # API 服务入口
│       ├── cmd         # 命令定义
│       ├── internal    # 私有应用代码
│       │   ├── entity  # 实体/模型定义 (DTO, Model)
│       │   ├── handler # 控制器层 (HTTP Handler)
│       │   ├── logic   # 业务逻辑层 (Service)
│       │   ├── repo    # 数据访问层 (Repository)
│       │   └── wire    # 依赖注入配置
│       └── main.go     # 程序入口
├── config              # 配置文件模板
├── deploy              # 部署相关 (Dockerfile, Docker Compose)
├── pkg                 # 公共库 (Utils, Middleware, Cache, etc.)
└── Makefile            # 构建与管理脚本
```

## 🚀 快速开始 (Quick Start)

### 1. 环境准备

确保你的本地环境已安装：
- [Go 1.25+](https://go.dev/dl/)
- [Docker](https://www.docker.com/) & Docker Compose (可选)

### 2. 初始化配置

复制示例配置文件并根据本地环境修改：

```bash
# 复制配置文件
cp config/config.example.yaml config/config.yaml

# 复制 CRUD 生成配置 (如果需要)
cp config/crud.example.yaml config/crud.yaml
```

编辑 `config/config.yaml`，配置数据库和 Redis 连接信息：

```yaml
database:
  driver: "postgres" # 或 mysql
  dsn: "host=127.0.0.1 user=postgres password=yourpass dbname=yourdb port=5432 ..."

redis:
  addr: "127.0.0.1:6379"
```

### 3. 运行项目

#### 方式 A: 本地直接运行

```bash
# 下载依赖
go mod tidy

# 编译并运行
make run
```

服务启动后，默认监听 `8080` 端口。

#### 方式 B: Docker 运行

```bash
# 启动所有服务 (App + DB + Redis)
make docker-dev
```

### 4. 访问文档

启动成功后，访问 Swagger 文档：
http://localhost:8080/swagger/index.html

## 💻 开发工作流

### 代码生成

项目大量使用 `go generate` 配合 Wire 和 Swag。修改代码后，请运行：

```bash
# 重新生成 Swagger 文档和 Wire 注入代码
go generate ./...
```

### 添加新模块

1. **Entity**: 在 `internal/entity/model` 定义数据库模型。
2. **Repo**: 在 `internal/repo` 实现数据访问接口。
3. **Logic**: 在 `internal/logic` 实现业务逻辑。
4. **Handler**: 在 `internal/handler` 定义 HTTP 接口。
5. **Wire**: 在 `internal/wire` 注册新的 Provider。

## 🧪 测试

运行单元测试：

```bash
make test
```
