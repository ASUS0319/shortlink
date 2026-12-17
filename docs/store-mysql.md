# MySQLStore(SQL 版)

项目完成后记得补一个context
```go

package store  
  
import "database/sql"  
  
type MySQLStore struct {  
    db *sql.DB  
}  
//依赖注入，缺点：没有检查db=nil  
func NewMySQLStore(db *sql.DB) *MySQLStore {  
    return &MySQLStore{db: db}  
}  
func (s *MySQLStore) Save(code, url string)error{  
    _, err := s.db.Exec("INSERT INTO `url` (code, url) VALUES(?, ?)", code, url)  
    return err  
}  
func (s *MySQLStore) Get(code string) (string, error) {  
    var url string  
    err := s.db.QueryRow("SELECT url FROM `url` WHERE code=?", code).Scan(&url)  
    if err == sql.ErrNoRows {  
       return "", ErrNotFound  
    }  
    return url, err  
}  
func (s *MySQLStore) Exists(url string) (string, bool) {  
    var code string  
    err := s.db.QueryRow("SELECT code FROM `url` WHERE url=?", url).Scan(&code)  
    if err != nil {  
       return "", false // 没查到，或查询出错  
    }  
    return code, true // 查到 → 存在  
}
```
## Exec，Query，QueryRow
`Exec`执行**不返回数据**的语句（INSERT/UPDATE/DELETE/CREATE…） 只告诉你影响了几行
`Query`执行 **SELECT**，可能返回**多行** 有结果行，要自己遍历
`QueryRow`执行 **SELECT**，只取**一行** 最多一行，有结果行，直接 Scan

`s.db` 是 `*sql.DB`，也就是**连接池**。每次调用方法时，它从池里借一条连接、执行、还回去。所以这三个方法本质是“借连接 + 发 SQL + 处理结果”的不同封装。
### 详解
#### Exec
Exec返回sql.Result接口与错误接口
sql.Result接口在标准库的定义：
```go
type Result interface {
    LastInsertId() (int64, error)//自增主键（INSERT 时有用）

    RowsAffected() (int64, error)//影响的行数
}
```
在本代码中
```go
 _, err := s.db.Exec("INSERT INTO `url` (code, url) VALUES(?, ?)", code, url) 
```
只用err接收了返回的错误接口
#### Query
Query返回\*sql.Rows与错误接口
```go
rows, err := s.db.Query("SELECT code, url FROM `url` ORDER BY id")
if err != nil {
    return err
}
defer rows.Close()              // ⚠️ 必须关，否则连接不归还

for rows.Next() {               // 一行一行往下走
    var code, url string
    if err := rows.Scan(&code, &url); err != nil {
        return err
    }
    fmt.Println(code, url)
}
if err := rows.Err(); err != nil {   // ⚠️ 遍历结束要检查错误
    return err
}
```

#### QueryRow
QueryRow返回\*sql.Row与错误接口,与Query的区别在于，他只返回一行。只有Scan一个方法
**使用要点**
-**没有查到行**：`Scan` 返回 `sql.ErrNoRows`（所以“没找到”和“真出错”都在 `Scan` 里体现）
-**查到多行**：只取第一行，**其余静默丢弃**——不会报错，但这是逻辑隐患
-**自动关闭**：`Scan` 内部会把底层 `Rows` 关掉并归还连接，不需要你 `defer Close`
