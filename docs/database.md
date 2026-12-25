# 数据库状态

## 现状

**主程序已接入 MySQL**(`store.NewMySQLStore`),数据落盘到 `shortlink` 库的 `url` 表。

| 项 | 状态 |
|---|---|
| 主程序使用的存储 | MySQL `store.NewMySQLStore(db)` |
| 数据落盘 | ✅ 是 |
| MySQL 驱动 | `github.com/go-sql-driver/mysql`(go.mod 已引入) |
| 内存实现 | `MemoryStore` 保留,可用于无数据库的本地调试 |

`cmd/server/main.go` 中的连接方式:

```go
db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/shortlink?parseTime=true")
// sql.Open 不会真正连接,必须 Ping 一次
if err := db.Ping(); err != nil { ... }
```

## 表结构

`url` 表的列:`id`(自增主键)、`code`(短码,**唯一索引 `uk_code`**)、`url`、`created_at`。

```sql
CREATE TABLE IF NOT EXISTS `url` (
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `code`       VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    `url`        VARCHAR(2048) NOT NULL,
    `created_at` DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    UNIQUE KEY `uk_url` (`url`(255))
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
```

> **`code` 必须是 `ascii_bin`(大小写敏感)**:base62 字符表包含大小写,
> 而 MySQL 默认的 `utf8mb4_0900_ai_ci` 大小写不敏感——`A`(编号 10)和 `a`(编号 36)
> 会被当成同一个短码,第 36 个短码插入时会报 `Error 1062`。
> 2026-12-25 已执行:
>
> ```sql
> ALTER TABLE `url`
>     MODIFY `code` VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL;
> ```
>
> `mysql.go` 的 SQL 写死了表名 `url`、列名 `code` / `url`。

## 发号器恢复(启动时)

`Shortener.seq` 是进程内 `atomic.Int64`,进程重启会归零;如果不管它,
重启后第一个短码又会是 `"1"`,而数据库里已经有 `code='1'`,会撞唯一索引:

```
Error 1062 (23000): Duplicate entry '1' for key 'url.uk_code'
```

现在的做法:**启动时从已有短码里恢复发号器**。

- `Store` 接口新增 `MaxID() (int64, error)`
- `MySQLStore.MaxID()`:`SELECT code FROM url`,用 `base62.Decode` 求出最大编号
- `MemoryStore.MaxID()`:遍历 `byCode`,解码取最大
- `Shortener.SetSeq(n)`:把 `seq` 设为 n
- `main.go` 启动时调用:`svc.SetSeq(maxID)`

这样重启后 `seq` 会从"库里最大编号"继续,不会再产生冲突。

## 缓存说明

缓存仍然是内存的(`cache.New()`)。重启后缓存为空,但 `Resolve` 会回源到 MySQL 并回填,
所以跳转依然正常,只是第一次访问会查库。

## 相关文件

| 文件 | 说明 |
|---|---|
| `internal/store/store.go` | `Store` 接口与 `ErrNotFound` |
| `internal/store/memory.go` | 内存实现 |
| `internal/store/mysql.go` | MySQL 实现(当前使用) |
| `docs/store-memory.md` | 内存存储设计笔记 |
| `docs/store-mysql.md` | MySQL 实现笔记 |
