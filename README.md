# shortlink

一个用 Go 实现的短链接服务(短网址服务)。

> 项目正在开发中,本 README 随进度更新。

## 这是什么

把长网址转成短码,访问短码时跳转到原网址:

```
编码:  编号 (10000) ──base62──► 短码 "0002bI" ──► 存库
跳转:  GET /0002bI ──► 直接按短码查库 ──► 302 跳转到原网址
```

核心特性:

- **幂等**:同一个网址重复提交,返回同一个短码
- **短码生成**:自增 ID + base62 编码,6 位可表示 568 亿个短码
- **缓存**:Cache-Aside,先查缓存,未命中查库并回填
- **存储抽象**:`Store` 接口,内存 / MySQL 可切换

## 技术栈

| 项 | 说明 |
|---|---|
| 语言 | Go 1.27(`net/http` 标准库,使用 Go 1.22+ 的路由语法) |
| 编码 | base62(`internal/base62`) |
| 存储 | 内存(`map` + `sync.RWMutex`),MySQL(`database/sql`) |
| 缓存 | 内存缓存(导入中) |

## 目录结构

```
.
├── cmd/server/            服务入口
├── internal/
│   ├── base62/            base62 编解码(含单元测试)
│   ├── cache/             缓存
│   ├── handler/           HTTP 处理器
│   ├── middleware/        中间件
│   ├── service/           业务逻辑
│   └── store/             存储层(接口 + 内存 + MySQL)
├── docs/                  学习笔记与设计记录
└── main.go                项目模板残留(待清理)
```

## 当前进度

| 模块 | 状态 |
|---|---|
| base62 编解码 | ✅ 完成,含单元测试 |
| 内存存储 | ✅ 完成(双 map + 读写锁,支持幂等查询) |
| MySQL 存储 | 🚧 基础增查已完成,待补错误处理与建表脚本 |
| service 层 | ✅ 幂等创建 + Cache-Aside 查询 |
| HTTP handler | 🚧 `POST /api/v1/links` 已完成,`GET /{code}` 跳转待补 |
| 缓存实现 | 🚧 接口文件已建,`Cache` 尚未实现 |
| 中间件 | 🚧 待实现 |
| 启动入口 | 🚧 `cmd/server/main.go` 待补 `main()` |

> ⚠️ 目前 `go build ./...` 还不能通过(缺 `cache.Cache` 实现、`cmd/server` 没有 `main`),下一步补这两块。

## 接口设计

### `POST /api/v1/links` — 创建短链

请求:

```json
{"url": "https://example.com"}
```

响应:

```json
{"code": "2bI", "url": "https://example.com"}
```

### `GET /{code}` — 跳转

`302` 跳转到目标网址。

## 运行

项目可编译后补充启动方式。

## 文档

学习笔记见 [docs/](docs/README.md)。
