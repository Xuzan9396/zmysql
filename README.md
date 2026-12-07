# ZMySQL - Go MySQL 数据库客户端库

ZMySQL 是一个简单易用的 Go MySQL 客户端库，提供类似 ORM 的查询/映射能力，支持普通 SQL 与存储过程，并提供：

- **全局客户端模式**（`zmysql` 包）：进程内单例，所有方法直接以包级函数形式暴露。
- **显式连接错误模式**：新服务可使用`ConnWithError`自行记录错误和决定退出方式。
- **实例客户端模式**（`zmysql/smysql` 子包）：返回 `*MySQLClient`，可同时持有多个连接池实例。

两种模式底层共用 `smysql.MySQLClient`，所有 API 一一对应。

---

## 特性

- 🚀 **双模式**：全局函数 + 实例方法
- 🎯 **泛型支持**：`int64`、`string` 单列/数组/映射的泛型版本
- 🔄 **自动映射**：通过 `db` 标签将列映射到结构体字段
- 🛡️ **NULL 安全**：基础类型 NULL 自动转换为对应零值
- 🧰 **存储过程**：所有查询/单列/数组/映射均有 `*Proc` 版本，并支持多结果集
- 📦 **JSON 结果**：`ExecByte`/`ExecProcByte` 直接返回 `[]byte` JSON
- 🔧 **连接池**：默认 100/50/4h，可通过 `With*` 选项覆盖
- 🐛 **调试模式**：`WithDebug()` 通过 `zlog` 打印 SQL 与参数
- 🔒 **回调式事务**：成功自动提交，error或panic自动回滚，支持全局与实例客户端

---

## 安装

```bash
go get github.com/Xuzan9396/zmysql
```

> 仅依赖：`github.com/go-sql-driver/mysql`、`github.com/Xuzan9396/zlog`。

---

## 快速开始

### 全局客户端模式

```go
package main

import (
    "fmt"
    "log"

    "github.com/Xuzan9396/zmysql"
)

type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
    Age  int    `db:"age"`
}

func main() {
    // 初始化全局连接（全局模式选项统一使用 zmysql.With*）
    err := zmysql.Conn("root", "123456", "127.0.0.1:3306", "testdb",
        zmysql.WithDebug(),
        zmysql.WithMaxOpenConns(100))
    if err != nil {
        log.Fatal(err)
    }
    defer zmysql.Close()

    var users []User
    if err := zmysql.Find(&users, "SELECT id, name, age FROM users WHERE age > ?", 18); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("found %d users\n", len(users))
}
```

### 实例客户端模式

```go
package main

import (
    "fmt"
    "log"

    "github.com/Xuzan9396/zmysql/smysql"
)

type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}

func main() {
    client, err := smysql.Conn("root", "123456", "127.0.0.1:3306", "testdb",
        smysql.WithDebug(),
        smysql.WithMaxOpenConns(100))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    var users []User
    if err := client.Find(&users, "SELECT id, name FROM users WHERE age > ?", 18); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("found %d users\n", len(users))
}
```

> **选项前缀规则**：在 `zmysql` 全局模式下使用 `zmysql.WithXxx()`；在 `smysql` 实例模式下使用 `smysql.WithXxx()`。两者底层返回同一类型，可混用，但建议保持一致以提升可读性。

---

## 连接配置

连接签名：

```go
// 全局兼容模式：连接失败保持历史行为并终止进程
func zmysql.Conn(username, password, addr, dbName string, opts ...func(*smysql.MySQLClient)) error

// 全局显式错误模式：连接失败返回error，由调用方决定是否退出
func zmysql.ConnWithError(username, password, addr, dbName string, opts ...func(*smysql.MySQLClient)) error

// 实例
func smysql.Conn(username, password, addr, dbName string, opts ...func(*smysql.MySQLClient)) (*smysql.MySQLClient, error)
```

内部生成的 DSN 形如：

```
{user}:{pass}@tcp({addr})/{db}?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=true&loc={loc}
```

默认值：

| 选项 | 默认值 |
|------|--------|
| `WithMaxOpenConns` | 100 |
| `WithMaxIdleConns` | 50 |
| `WithConnMaxLifetime` | 4h |
| `WithLoc` | `Local` |
| `WithDebug` | 关闭 |

### 选项一览

```go
// 全局模式
zmysql.WithDebug()                       // 启用 SQL 日志
zmysql.WithMaxOpenConns(100)             // 最大连接数
zmysql.WithMaxIdleConns(50)              // 最大空闲连接数
zmysql.WithConnMaxLifetime(4*time.Hour)  // 连接最大生存时间
zmysql.WithLoc("America/New_York")       // 时区，会自动 URL 编码

// 实例模式
smysql.WithDebug()
smysql.WithMaxOpenConns(100)
smysql.WithMaxIdleConns(50)
smysql.WithConnMaxLifetime(4*time.Hour)
smysql.WithLoc("UTC")
```

### 关闭连接

```go
zmysql.Close()    // 全局模式
client.Close()    // 实例模式
```

---

## API 速查表

按返回内容分类，所有方法均同时存在「SQL」和「存储过程」两个版本，`*Proc` 后缀代表存储过程版本。`*Proc` 在内部会自动拼接 ``CALL `procName`(?,?,...)``。

| 用途 | SQL | 存储过程 |
|------|-----|---------|
| 查多条记录到结构体切片 | `Find(dest, query, args...)` | `FindProc(dest, procName, args...)` |
| 查单条记录到结构体 | `First(dest, query, args...) (bool, error)` | `FirstProc(...)` |
| 查单列单值到任意基础类型 | `FirstCol(dest, query, args...) (bool, error)` | `FirstColProc(...)` |
| 查单列单值（int64） | `FirstColInt64(query, args...) (int64, bool, error)` | `FirstColProcInt64(...)` |
| 查单列单值（string） | `FirstColString(query, args...) (string, bool, error)` | `FirstColProcString(...)` |
| 查单列单值（泛型） | `FirstColAny[T](query, args...)` | `FirstColProcAny[T](...)` |
| 查指定字段数组（int64） | `FindArrayInt64(field, query, args...)` | `FindProcArrayInt64(field, procName, args...)` |
| 查指定字段数组（string） | `FindArrayString(field, query, args...)` | `FindProcArrayString(field, procName, args...)` |
| 查指定字段数组（泛型） | `FindArray[T](field, query, args...)` | `FindProcArray[T](field, procName, args...)` |
| 查键值映射（泛型） | `FindMap[K, V](keyField, valueField, query, args...)` | `FindProcMap[K, V](keyField, valueField, procName, args...)` |
| 多结果集 | — | `FindMultipleProc(dests, procName, args...)` |
| Exec（增删改） | `Exec(query, args...) (bool, error)` | — |
| Exec 并返回自增 ID | `ExecFindLastId(query, args...) (int64, error)` | — |
| Exec 返回 JSON | `ExecByte(query, isList, args...) ([]byte, error)` | `ExecProcByte(procName, isList, args...) ([]byte, error)` |

> 泛型类型约束：`FindArray*`、`FirstColAny*`、`FindArray` 仅支持 `int64 | string`；`FindMap`/`FindProcMap` 的 key 为 `comparable`，value 为 `any`（当 valueField 为空时 value 必须是结构体）。

### 实例模式下的泛型方法

Go 不支持方法上的泛型，因此实例模式下的泛型函数都通过 `smysql` 包级函数提供，**第一个参数必须传入 `*MySQLClient`**：

```go
import "github.com/Xuzan9396/zmysql/smysql"

client, _ := smysql.Conn("root", "123456", "127.0.0.1:3306", "testdb")
defer client.Close()

// 单列泛型
id, found, err   := smysql.FirstColAny[int64](client,    "SELECT id FROM users WHERE name = ?", "alice")
name, found, err := smysql.FirstColProcAny[string](client, "Proc_GetName", 1)

// 数组泛型
ids, err   := smysql.FindArray[int64](client,    "id",   "SELECT id, name FROM users WHERE active = ?", true)
names, err := smysql.FindProcArray[string](client,"name","Proc_GetNames", "admin")

// 映射泛型
m,  err := smysql.FindMap[int64, string](client,    "id", "name", "SELECT id, name FROM users")
m2, err := smysql.FindProcMap[int64, User](client,  "id", "",     "Proc_GetUsers", 6)
```

非泛型方法则直接作为 `*MySQLClient` 的成员方法调用，例如 `client.Find(...)`、`client.FirstColInt64(...)`、`client.ExecFindLastId(...)`，签名与 `zmysql.*` 全局函数完全一致。

---

## 回调式事务

全局客户端和实例客户端都支持回调式事务。回调返回 `nil` 时自动提交；返回 `error` 时自动回滚；发生 `panic` 时先回滚，再将 panic 值转换为 error 返回。

```go
err := zmysql.Transaction(context.Background(), func(tx *zmysql.Tx) error {
    if _, err := tx.Exec("UPDATE accounts SET balance=balance-? WHERE id=?", 10, 1); err != nil {
        return err
    }
    if _, err := tx.Exec("UPDATE accounts SET balance=balance+? WHERE id=?", 10, 2); err != nil {
        return err
    }
    return nil
})
```

实例模式使用 `client.Transaction(ctx, func(tx *smysql.Tx) error { ... })`。事务对象提供 `Exec`、`Find`、`First`、`FirstCol` 及对应存储过程方法。不要在回调中手工提交或回滚，事务边界由库统一管理。

---

## 基础查询

### Find — 查多条

```go
type User struct {
    ID       int64     `db:"id"`
    Name     string    `db:"name"`
    Email    string    `db:"email"`
    CreateAt time.Time `db:"created_at"`
}

var users []User
err := zmysql.Find(&users, "SELECT id, name, email, created_at FROM users WHERE age > ?", 18)
```

要求：`dest` 必须是 `*[]Struct`。

### First — 查单条

```go
var user User
found, err := zmysql.First(&user, "SELECT id, name FROM users WHERE id = ?", 1)
if err != nil { /* ... */ }
if !found { fmt.Println("not found") }
```

要求：`dest` 必须是 `*Struct`。返回 `found=true` 表示有数据。

### FirstCol — 查单列任意基础类型

```go
var name string
found, err := zmysql.FirstCol(&name, "SELECT name FROM users WHERE id = ?", 1)

var count int64
found, err = zmysql.FirstCol(&count, "SELECT COUNT(*) FROM users")

var avg float64
found, err = zmysql.FirstCol(&avg, "SELECT AVG(age) FROM users")

var active bool
found, err = zmysql.FirstCol(&active, "SELECT is_active FROM users WHERE id = ?", 1)
```

底层会校验只能有一列，多列时返回错误。NULL 自动转为 Go 零值。

### FirstColInt64 / FirstColString — 类型化单列

适用于不想声明变量再传指针的场景：

```go
count, found, err := zmysql.FirstColInt64("SELECT COUNT(*) FROM users WHERE active = ?", true)

name, found, err := zmysql.FirstColString("SELECT name FROM users WHERE id = ?", 1)
```

### FirstColAny[T] — 泛型单列

```go
count, found, err := zmysql.FirstColAny[int64]("SELECT MAX(age) FROM users")
name, found, err  := zmysql.FirstColAny[string]("SELECT name FROM users WHERE id = ?", 1)
```

---

## 数组查询

`FindArray*` 系列只会取出指定列的值（其他列被忽略），**NULL 会被过滤**，结果集为空时返回 `nil, nil`。

```go
// 非泛型
ids, err   := zmysql.FindArrayInt64("id", "SELECT id, name FROM users WHERE active = ?", true)
names, err := zmysql.FindArrayString("name", "SELECT id, name FROM users WHERE dept = ?", "IT")

// 泛型（推荐）
ids, err   := zmysql.FindArray[int64]("id",   "SELECT id, name FROM users WHERE active = ?", true)
names, err := zmysql.FindArray[string]("name","SELECT id, name FROM users WHERE dept = ?", "IT")
```

字段名必须存在于查询结果列中，否则返回错误。

---

## 映射查询 FindMap

`FindMap[K, V](keyField, valueField, query, args...)`：

- `keyField` **不能为空**，否则返回错误。
- `valueField == ""` 且 `V` 是结构体时，整行扫描到结构体后填入 map。
- `valueField != ""` 时按指定列扫描为基础类型（`int64` / `string`）。
- key 为 NULL 的行会被**跳过**；value 为 NULL 时使用 `V` 的零值。
- 空结果返回 `nil, nil`。

```go
// map[int64]string
m, err := zmysql.FindMap[int64, string]("id", "name",
    "SELECT id, name FROM users WHERE active = ?", true)

// map[string]int64
m2, err := zmysql.FindMap[string, int64]("name", "id",
    "SELECT id, name FROM users")

// map[int64]User —— valueField 留空，整行映射到结构体
type User struct {
    ID   int64  `db:"id"`
    Name string `db:"name"`
}
m3, err := zmysql.FindMap[int64, User]("id", "",
    "SELECT id, name FROM users WHERE dept = ?", "IT")
```

存储过程版本同理：

```go
m, err := zmysql.FindProcMap[int64, string]("id", "name", "Proc_GetUsers", 6)
```

---

## 执行操作

### Exec — INSERT / UPDATE / DELETE

```go
ok, err := zmysql.Exec("UPDATE users SET age = ? WHERE id = ?", 26, 1)
// ok == true 表示影响行数 > 0
```

### ExecFindLastId — 取自增 ID

```go
id, err := zmysql.ExecFindLastId(
    "INSERT INTO users(name, email, age) VALUES(?, ?, ?)",
    "Alice", "alice@example.com", 30,
)
```

### ExecByte / ExecProcByte — 直接返回 JSON

适合接口直出场景。第二个参数控制返回单条对象还是数组：

```go
import "github.com/Xuzan9396/zmysql"

// HAS_ONE：取第一行，序列化为 JSON 对象
b, err := zmysql.ExecByte(
    "SELECT id, name FROM users WHERE id = ?",
    zmysql.HAS_ONE, 1)
// b => {"id":1,"name":"John"}

// HAS_LIST：序列化为 JSON 数组
b, err = zmysql.ExecByte(
    "SELECT id, name FROM users WHERE active = ?",
    zmysql.HAS_LIST, true)
// b => [{"id":1,"name":"John"},{"id":2,"name":"Jane"}]

// 存储过程版本
b, err = zmysql.ExecProcByte("Proc_GetUserStats", zmysql.HAS_LIST, "2025")
```

注意：

- JSON 字段名使用查询返回的**列名（含别名）**，不依赖 `db` 标签。
- 数据库列的 `[]byte` 值（如 `VARCHAR`/`TEXT`）会按 Go 的 `encoding/json` 默认行为序列化为 Base64 字符串；如需可读字符串请在 SQL 中显式 `CONVERT/CAST` 或选用其他查询接口。

---

## 存储过程

所有查询/单列/数组/映射方法都有 `*Proc` 版本，参数为存储过程名 + 实参列表：

```go
// 多条
var users []User
err := zmysql.FindProc(&users, "Proc_GetActiveUsers", 18)

// 单条
var u User
found, err := zmysql.FirstProc(&u, "Proc_GetUserById", 1)

// 单列（任意基础类型）
var n string
found, err = zmysql.FirstColProc(&n, "Proc_GetUserName", 1)

// 单列（类型化 / 泛型）
cnt, found, err  := zmysql.FirstColProcInt64("Proc_GetUserCount", "active")
name, found, err := zmysql.FirstColProcString("Proc_GetUserName", 1)
id,   found, err := zmysql.FirstColProcAny[int64]("Proc_GetUserId", 1)

// 数组
ids,   err := zmysql.FindProcArrayInt64("id",   "Proc_GetUserIds", "IT")
names, err := zmysql.FindProcArrayString("name","Proc_GetUserNames", "admin")
ids2,  err := zmysql.FindProcArray[int64]("id", "Proc_GetUserIds", "IT")

// 映射
m, err := zmysql.FindProcMap[int64, string]("id", "name", "Proc_GetUserMap")
```

### 多结果集 FindMultipleProc

```go
type UserRow struct {
    ID   int    `db:"id"`
    Name string `db:"name"`
}
type Stats struct {
    Total int `db:"total"`
}
type Summary struct {
    Mingzi string `db:"mingzi"`
}

var users []UserRow   // 第一个结果集：列表
var total Stats       // 第二个结果集：单条
var summary Summary   // 第三个结果集：单条

err := zmysql.FindMultipleProc(
    []any{&users, &total, &summary},
    "Proc_FindMultiple",
)
```

规则：

- `dest` 中每个元素都必须是指针。
- 每个元素既可以是 `*Struct`（取第一行），也可以是 `*[]Struct`（取整组）。
- 实际返回的结果集数若超出 `dest` 长度会报错。

---

## 结构体映射

通过 `db` 标签把列绑定到字段。**未带 `db` 标签的字段会被忽略**。

```go
type User struct {
    ID          int64     `db:"id"`
    FirstName   string    `db:"first_name"`
    LastName    string    `db:"last_name"`
    Email       string    `db:"email"`
    Age         int       `db:"age"`
    IsActive    bool      `db:"is_active"`
    CreatedAt   time.Time `db:"created_at"`
    Score       float64   `db:"score"`
    ProfilePic  []byte    `db:"profile_pic"`
    UnmappedRaw string    // 无 db 标签 → 不参与扫描
}
```

支持的基础类型：

| 字段类型 | 内部 Null Scanner |
|---------|------------------|
| `string` | `sql.NullString` |
| `int`/`int8`/`int16`/`int32`/`int64` | `sql.NullInt64` |
| `uint`/`uint8`/`uint16`/`uint32`/`uint64` | `sql.NullInt64`（负值会报错） |
| `float32`/`float64` | `sql.NullFloat64` |
| `bool` | `sql.NullBool` |
| 其他类型 | `reflect.New(fieldType)`，需自行实现 `sql.Scanner` |

### 自定义 Scanner 示例

对于 `time.Time` 等非基础类型，可以包一层并实现 `sql.Scanner`：

```go
type MyTime struct {
    time.Time
}

func (t *MyTime) Scan(value interface{}) error {
    v, ok := value.(time.Time)
    if !ok {
        return fmt.Errorf("failed to scan MyTime: %v", value)
    }
    t.Time = v
    return nil
}

func (t *MyTime) MarshalJSON() ([]byte, error) {
    return json.Marshal(t.Time.Format("2006-01-02 15:04:05"))
}

type City struct {
    ID        int    `db:"id"`
    Name      string `db:"name"`
    CreatedAt MyTime `db:"created_at"`
}
```

> 提示：DSN 默认 `parseTime=true`，`time.Time` 字段可直接使用；如对时区敏感请通过 `WithLoc()` 设置。

---

## NULL 值处理

数据库 NULL 会被自动转换为字段对应的 Go 零值：

| 字段类型 | NULL 时的值 |
|---------|------------|
| 字符串 | `""` |
| 整数/无符号整数 | `0` |
| 浮点 | `0.0` |
| 布尔 | `false` |

`FindArrayInt64` / `FindArrayString` 等数组查询会**直接跳过**为 NULL 的行。

`FindMap` 的 key 为 NULL 时**跳过该行**；value 为 NULL 时使用值类型零值。

---

## 事务

库本身未封装事务，可直接使用底层 `*sql.DB`：

```go
client, err := smysql.Conn("root", "123456", "127.0.0.1:3306", "testdb")
if err != nil {
    log.Fatal(err)
}
defer client.Close()

tx, err := client.DB.Begin()
if err != nil {
    log.Fatal(err)
}

if _, err := tx.Exec("INSERT INTO users(name) VALUES(?)", "John"); err != nil {
    tx.Rollback()
    log.Fatal(err)
}
if _, err := tx.Exec("UPDATE accounts SET balance = balance - 100 WHERE user_id = ?", 1); err != nil {
    tx.Rollback()
    log.Fatal(err)
}
if err := tx.Commit(); err != nil {
    log.Fatal(err)
}
```

> 全局模式同样可以通过未导出的全局 client 访问，但更推荐在需要事务时直接使用实例模式。

---

## 调试与日志

启用 `WithDebug()` 后，所有查询/执行调用都会通过 `github.com/Xuzan9396/zlog` 打印：

```
sql:SELECT id FROM users WHERE age > ?, args:[18]
```

存储过程方法打印的 query 是存储过程名（不是拼接后的 `CALL` 语句）。

---

## 完整示例

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/Xuzan9396/zmysql"
)

type User struct {
    ID        int64     `db:"id"`
    Name      string    `db:"name"`
    Email     string    `db:"email"`
    Age       int       `db:"age"`
    IsActive  bool      `db:"is_active"`
    CreatedAt time.Time `db:"created_at"`
}

func main() {
    err := zmysql.Conn("root", "123456", "127.0.0.1:3306", "testdb",
        zmysql.WithDebug(),
        zmysql.WithMaxOpenConns(50),
        zmysql.WithConnMaxLifetime(2*time.Hour),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer zmysql.Close()

    // 1. 多条
    var users []User
    if err := zmysql.Find(&users, "SELECT * FROM users WHERE is_active = ?", true); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("active users: %d\n", len(users))

    // 2. 单条
    var u User
    if found, err := zmysql.First(&u, "SELECT * FROM users WHERE id = ?", 1); err != nil {
        log.Fatal(err)
    } else if found {
        fmt.Printf("user: %+v\n", u)
    }

    // 3. 单列 - 类型化
    cnt, _, err := zmysql.FirstColInt64("SELECT COUNT(*) FROM users")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("total: %d\n", cnt)

    // 4. 数组 - 泛型
    ids, err := zmysql.FindArray[int64]("id", "SELECT id FROM users WHERE age > ?", 18)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("adult ids: %v\n", ids)

    // 5. 映射 - 泛型
    nameByID, err := zmysql.FindMap[int64, string]("id", "name", "SELECT id, name FROM users")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("name map: %v\n", nameByID)

    // 6. 写入并取自增 ID
    id, err := zmysql.ExecFindLastId(
        "INSERT INTO users(name, email, age, is_active) VALUES(?, ?, ?, ?)",
        "New User", "new@example.com", 25, true,
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("new id: %d\n", id)

    // 7. 更新
    if ok, err := zmysql.Exec("UPDATE users SET age = ? WHERE id = ?", 26, id); err != nil {
        log.Fatal(err)
    } else if ok {
        fmt.Println("updated")
    }

    // 8. JSON 输出
    raw, err := zmysql.ExecByte("SELECT id, name FROM users LIMIT 5", zmysql.HAS_LIST)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("json: %s\n", string(raw))
}
```

---

## 注意事项

1. **字段必须导出**：结构体字段必须以大写字母开头才能被反射赋值。
2. **`db` 标签必须精确匹配**：包括大小写。
3. **`First`/`FirstProc` 要求 `*Struct`，`Find`/`FindProc` 要求 `*[]Struct`**，否则会返回错误。
4. **`FirstCol` 只允许一列**：多列结果会返回错误。
5. **`FindArray*` 会过滤 NULL**，没有匹配数据时返回 `nil, nil`。
6. **`FindMap*` 的 key 为 NULL 会跳过该行**；空结果返回 `nil, nil`。
7. **泛型约束**：`int64 | string`（数组/单列）；map key 为 `comparable`，value 为 `any`（valueField 为空时必须是结构体）。
8. **连接管理**：实例模式注意 `defer client.Close()`；全局模式 `defer zmysql.Close()`。
9. **SQL 注入**：永远使用占位符 `?` 而不是字符串拼接。

---

## 许可证

MIT License
