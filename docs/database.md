# 数据库状态

## 结论

**目前主程序用的不是数据库,是内存存储。**

| 项 | 状态 |
|---|---|
| 主程序使用的存储 | **内存存储** `store.NewMemoryStore()` |
| 数据是否落盘 | ❌ 否,进程退出即丢失 |
| MySQL 存储实现 | 已有 `internal/store/mysql.go` 的 `MySQLStore` |
| MySQL 是否接入主程序 | ❌ 未接入 |
| MySQL 驱动依赖 | ❌ `go.mod` 中没有 |
| 建表 SQL | ❌ 仓库中没有 |

## 为什么关闭程序后数据库是空的

`cmd/server/main.go` 里创建存储的代码是:

```go
st := store.NewMemoryStore()   // 内存存储,不是数据库
```

`MemoryStore` 内部是两个 `map`(`byCode` / `byURL`)加一把读写锁。
**程序运行时,短码只存在这两个 map 里;进程一退出,内存释放,数据就没了。**
所以去数据库里查是空的——程序从头到尾都没有连接过数据库。

另外,`internal/store/mysql.go` 虽然写了 `MySQLStore`,但:

1. 没有被 `main.go` 使用;
2. `mysql.go` 只 `import "database/sql"`,**没有导入 MySQL 驱动**;
3. `go.mod` 里没有任何依赖,所以 `sql.Open("mysql", ...)` 会报
   `sql: unknown driver "mysql"`;
4. 仓库里没有建表 SQL。

## 想接入 MySQL 需要三步

### 1. 建库建表

```sql
CREATE DATABASE IF NOT EXISTS shortlink DEFAULT CHARACTER SET utf8mb4;

USE shortlink;

CREATE TABLE IF NOT EXISTS `url` (
    `code` VARCHAR(16)   NOT NULL,
    `url`  VARCHAR(2048) NOT NULL,
    PRIMARY KEY (`code`),
    KEY `idx_url` (`url`(255))
) ENGINE = InnoDB;
```

> 表名必须是 `url`,列名必须是 `code` 和 `url`——`mysql.go` 里的 SQL 是写死的。

### 2. 引入驱动

```powershell
go get github.com/go-sql-driver/mysql
```

### 3. 修改 `cmd/server/main.go`

```go
import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
    // ...
)

func main() {
    db, err := sql.Open("mysql",
        "user:password@tcp(127.0.0.1:3306)/shortlink?parseTime=true")
    if err != nil {
        slog.Error("open mysql failed", "err", err)
        os.Exit(1)
    }
    // sql.Open 不会真正连接,必须 Ping 一次
    if err := db.Ping(); err != nil {
        slog.Error("ping mysql failed", "err", err)
        os.Exit(1)
    }
    defer db.Close()

    st := store.NewMySQLStore(db)   // 换成 MySQL
    // ...
}
```

改完启动,创建短链后再查库就能看到数据;重启程序数据也还在。

> 注意:缓存仍然是内存的(`cache.New()`),重启后缓存为空,
> 但 `Resolve` 会回源到 MySQL 并回填,所以跳转依然正常,
> 只是第一次访问会查库。

## 相关文件

| 文件 | 说明 |
|---|---|
| `internal/store/store.go` | `Store` 接口与 `ErrNotFound` |
| `internal/store/memory.go` | 内存实现(当前使用) |
| `internal/store/mysql.go` | MySQL 实现(未接入) |
| `docs/store-memory.md` | 内存存储设计笔记 |
| `docs/store-mysql.md` | MySQL 实现笔记 |
