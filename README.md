# shortlink

一个用 Go 实现的短链接服务(短网址服务)。

> 项目正在开发中,本 README 随进度更新。

## 这是什么

把长网址转成短码,访问短码时跳转到原网址:

```
编码:  编号 ──base62──► 短码 ──► 存库
跳转:  GET /shorten/{code} ──► 先查缓存,未命中查库 ──► 307 跳转到原网址
```

核心特性:

- **幂等**:同一个网址重复提交,返回同一个短码
- **短码生成**:自增 ID + base62 编码
- **缓存**:Cache-Aside,先查缓存,未命中查库并回填
- **存储抽象**:`Store` 接口,内存 / MySQL 可切换
- **中间件**:RequestID / AccessLog / Recovery
- **结构化日志**:slog 输出 JSON

## 技术栈

| 项 | 说明 |
|---|---|
| 语言 | Go 1.27 |
| Web 框架 | Gin v1.12 |
| 编码 | base62(`internal/base62`) |
| 存储 | MySQL(`database/sql` + `go-sql-driver/mysql`);内存实现保留 |
| 缓存 | 内存缓存(暂无 TTL) |
| 日志 | `log/slog`(JSON) |

## 目录结构

```
.
├── cmd/server/            服务入口
├── internal/
│   ├── base62/            base62 编解码(含单元测试)
│   ├── cache/             内存缓存
│   ├── handler/           HTTP 处理器
│   ├── middleware/        RequestID / AccessLog / Recovery
│   ├── service/           业务逻辑(幂等 + Cache-Aside)
│   └── store/             存储层(接口 + 内存 + MySQL)
├── docs/                  学习笔记与设计记录
├── Dockerfile
└── README.md
```

## 当前进度

| 模块 | 状态 |
|---|---|
| base62 编解码 | ✅ 完成,含单元测试 |
| 内存存储 | ✅ 完成(双 map + 读写锁) |
| MySQL 存储 | ✅ 已接入主程序(驱动 + 表 + 启动恢复发号器) |
| Web 框架 | ✅ Gin(handler 与中间件均为 Gin 写法) |
| service 层 | ✅ 幂等创建 + Cache-Aside 查询 |
| HTTP handler | ✅ 创建 / 跳转两个接口 |
| 缓存实现 | ✅ 内存缓存(无 TTL、无淘汰) |
| 中间件 | ✅ RequestID / AccessLog / Recovery |
| 启动入口 | ✅ `cmd/server/main.go` |
| Dockerfile | ✅ 已提供(本机未装 Docker,尚未实际构建) |

## 接口设计

### `POST /shorten` — 创建短链

请求:

```json
{"url": "https://example.com"}
```

响应:

```json
{"code": "1", "url": "https://example.com"}
```

### `GET /shorten/{code}` — 跳转

`307` 跳转到目标网址;短码不存在返回 `404`。

## 数据库状态

主程序当前使用 **MySQL**(`store.NewMySQLStore`),数据落盘到 `shortlink` 库的 `url` 表。
内存实现 `MemoryStore` 仍保留,可用于无数据库的本地调试。

- 表 `url`:列 `id`(自增)、`code`、`url`、`created_at`;**`code` 有唯一索引**
- 启动时通过 `Store.MaxID()` 读出已有短码的最大编号并恢复发号器,
  避免重启后短码从 `"1"` 重新开始而撞上已有数据

详见 [docs/database.md](docs/database.md)。

## 运行

环境:Go 1.27+,端口 8080。

```powershell
cd 项目目录
go run ./cmd/server
```

启动后另开一个终端验证:

```powershell
# 创建短链
Invoke-RestMethod -Uri "http://127.0.0.1:8080/shorten" -Method Post `
  -ContentType "application/json" -Body '{"url":"https://go.dev"}'

# 访问短码(返回 307 和 Location)
curl.exe -i http://127.0.0.1:8080/shorten/1
```

Docker(需先安装 Docker):

```powershell
docker build -t shortlink:dev .
docker run --rm -p 8080:8080 shortlink:dev
```

## 文档

学习笔记与设计记录见 [docs/](docs/README.md)。
