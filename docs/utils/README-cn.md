# `typed/utils` — Typed

[![codecov](https://codecov.io/gh/qianwj/typed/graph/badge.svg?flag=utils)](https://codecov.io/gh/qianwj/typed)

模块里有两个子包，正好对应"通用工具"这一主题：

- [`utils/objects`](#utilsobjects) —— 基于反射的动态值辅助函数：`IsNil`、`Equals`、`Cast`、`TryCast`。除 `option` 和 `result`（用于 ADT 形态的包装）之外无外部依赖。
- [`utils/json`](#utilsjson) —— 基于 [`encoding/json/v2`](https://pkg.go.dev/encoding/json/v2) 的 `Result` 风格编解码：`Encode`、`Decode`。

> **Typed** 工具集的一部分。Looking for the English version? See [README.md](./README.md)。

## 目录

- [目录结构](#目录结构)
- [`utils/objects`](#utilsobjects)
  - [`IsNil[T]`](#isnilt-value-t-bool)
  - [`Equals[T]`](#equalst-a-b-t-bool)
  - [`Cast[T]` / `TryCast[T]`](#castt--trycastt)
- [`utils/json`](#utilsjson)
  - [`Encode[T]`](#encodet-t-opts-jsonoptions-resultbyte)
  - [`Decode[T]`](#decodetdata-byte-resultt)
  - [例子](#例子)
- [与其他包的关系](#与其他包的关系)

## 目录结构

```text
utils/
├── mod.go (无 —— 包级文档放在子包里)
├── objects/
│   ├── nil_checker.go
│   ├── equals.go
│   ├── cast.go
│   └── ...
└── json/
    ├── encoder.go
    ├── decoder.go
    └── ...
```

`utils` 这个 Go 模块只是作为两个子包的容器存在，没有顶层的 `utils` 包。两个子包各自是独立的 Go module，可以单独 `go get`。

## `utils/objects`

依赖：Go 标准库、`adt/option`、`adt/result`。

```go
import "github.com/qianwj/typed/utils/objects"
```

### `IsNil[T any](value T) bool`

按 Go 的 nil 语义报告 `value` 是否为 nil：

- untyped nil 接口。
- typed nil：指针 / map / slice / channel / function / interface。
- `int` / `string` / 结构体 / 数组 —— 永不为 nil，返回 `false`。

```go
var p *Foo
objects.IsNil(p)             // true
objects.IsNil(nil)           // true
objects.IsNil((*Foo)(nil))   // true
objects.IsNil([]int(nil))    // true
objects.IsNil(0)             // false
```

`IsNil` 是 `option.OfNullable` 和 `objects.Cast` 的 typed nil 分支的原始工具 —— 任何 Go 类型系统会让 typed nil 藏进 interface 的场景都用得上。

### `Equals[T any](a, b T) bool`

比 `reflect.DeepEqual` 更人性化的"深度相等"。在三个有意为之的地方不同：

1. **自定义 `Equal` 方法分派。** 如果任一侧的动态类型定义了 `func (T) Equal(T) bool`，会调用该方法，**不走结构递归**。哪一侧的动态类型有 `Equal` 方法，那一侧就作为权威来源。两侧都检查，所以 `Equals(a, b) == Equals(b, a)` 在单边实现时仍然成立 —— 单边实现那一侧的方法在两个方向上都会被调到。`time.Time` 之类没有声明接口但方法签名匹配的类型也能被识别 —— 反射按"形"找，不按"名"找。

2. **nil 与空集合的归一化（递归）。** nil 切片与空非 nil 切片在每一层都被视为相等；map 同理。`reflect.DeepEqual` 在这些对上返回 `false`，调用方通常不想要这个答案。

3. **typed nil 上的 `Equal` 不会触发 panic。** 若 `Equal` 是指针接收者且任一操作数是 typed nil 指针，两边都 nil 返回 `true`，否则 `false`，**绝不**调用 nil 接收者的方法。这避免了"先调 `Equal` 再 nil 检查"那种朴素写法会触发的 panic。

其它方面沿用 `reflect.DeepEqual`：解引用指针、字段逐个比（含未导出字段）、数组逐元素比、循环结构不爆栈。

#### 启用自定义 `Equal`

只要你的类型有签名严格为 `func (T) Equal(T) bool` 的方法即可，**不需要**实现 `objects.Equaler`（该接口已保留用于文档/类型提示，但 `Equals` 不会要求）。签名不匹配（例如 `Equal(Interface) bool`）时 `Equals` 不会采用，会回退到结构递归。

```go
type Vec2 struct{ X, Y int }
func (a Vec2) Equal(b Vec2) bool { return a.X == b.X && a.Y == b.Y }

objects.Equals(Vec2{1, 2}, Vec2{1, 2}) // true（走 Equal）
objects.Equals([]int(nil), []int{})    // true（nil/空归一化）
```

### `Cast[T]` / `TryCast[T]`

`Cast` 和 `TryCast` 是对 Go `v.(T)` 类型断言的类型化包装。它们的底层逻辑一致，区别只在返回的形态。

#### `TryCast[T any](v any) option.Option[T]`

present / absent 的 Option 形态。可与 `Map`、`FlatMap`、`Filter`、`OrElse` 链式组合。`TryCast` 是想要把断言结果继续接 Option 组合子、或者取值/取零值 fallback 而不想付出 Result 分配时的合适选择。

#### `Cast[T any](v any) result.Result[T]`

success / failure 的 Result 形态。可与 `Map`、`Recover`、`OrElse` 链式组合。`Cast` 是想沿 Result 链把断言结果往下传时的合适选择。

两个函数共享同一套底层语义：

- 匹配的断言 —— `v` 的动态类型等于 `T`（对接口目标则实现 `T`）—— 产出 success / present 结果，携带断言出的值。
- 不匹配的断言 —— 产出 absent Option（`TryCast`）或 failure Result，错误消息形式为 `objects.Cast: cannot assert <actual> as <target>`（`Cast`）。
- typed nil 指针 / slice / map / chan / func / interface 是匹配的：success 携带 typed nil 值，而不是 `T` 的零值。这与 Go 内置的 `v.(T)` 语义一致，也是项目其它地方依赖的"present but nil"语义。
- nil 接口失败。`Cast` 永不 panic。

```go
objects.Cast[int](42).OrElse(0)               // 42
objects.Cast[int64](int32(42)).IsFailure()   // true（不是转换）
objects.Cast[int](nil).IsFailure()            // true
objects.Cast[*int]((*int)(nil)).IsSuccess()   // true: typed nil 视为匹配

objects.TryCast[int]("oops").OrElse(0)        // 0（Option 路径）
objects.TryCast[int](42).Map(func(n int) int { return n * 2 }).Get() // 84
```

`Cast` 不做类型转换：`int32` 值传给 `int64` 目标是失败，不是转换。接口目标 `T` 要求 `v` 的动态类型实现 `T`。

## `utils/json`

依赖：Go 标准库、`encoding/json/v2`、`adt/result`。

```go
import (
    "github.com/qianwj/typed/utils/json"
    "github.com/qianwj/typed/adt/result"
    jsonopts "github.com/go-json-experiment/json/options" // 可选
)
```

### `Encode[T any](t T, opts ...json.Options) result.Result[[]byte]`

把值 `t` 序列化为 JSON 字节切片并以 `Result[[]byte]` 返回：

- 成功路径：携带 JSON 字节。
- 失败路径：携带 `encoding/json/v2` 的错误（**未包装**）。需要区分 JSON 错误时用 `errors.Is` / `errors.As` 对照 v2 错误类型。

`Encode` 内部用 `result.Wrap` 适配 `json.Marshal` 的 `([]byte, error)`，所以一次调用就拿到 `Result` —— 调用点不需要 `if err != nil`。

#### 选项

`opts` 是 `encoding/json/v2` 的可变 `json.Options`（`jsonopts.Options`）。每个选项是一个 property setter，后面的覆盖前面的。常见用途：

```go
data := json.Encode(value, json.Deterministic(true))
```

v2 选项不是 v1 `json.Marshal` 的 tag（如 `MarshalJSON` / `UnmarshalJSON`）。v2 的选项是运行时配置；tag 与 `Marshaler` 方法依然是控制产物内容的标准方式。

#### 与 `Decode` 的往返

`Encode` 与 `Decode` 互逆：相同目标类型往返一次后，**按 Go `==` 比较解码字段**得到相等值（除 channel / function / complex 这些 JSON 不可表达的字段外）。这是项目其它部分依赖的契约；`encoder_test.go` 显式覆盖了它。

#### 内存

`Encode` 会**为编码结果分配全新的 `[]byte`**，调用方拥有这段切片并可在消费 `Result` 后立即复用 / 池化 / 释放。输入值 `t` 在 `Encode` 返回后即可修改 —— `json.Marshal` 不会保留它。

#### HTML 转义

与 v1 不同，v2 默认**不做** HTML 转义。值中含 `<` / `>` / `&` 时会被原样写出。需要 HTML 转义时请单独跑一遍转义步骤，或显式给 v1 风格选项。

### `Decode[T any](data []byte) result.Result[T]`

把 `data` 解码到类型 `T` 并以 `Result[T]` 返回。

- 成功路径：解码后的 `T` 值。
- 失败路径：底层 `encoding/json/v2` 错误（**未包装**）。

```go
r := json.Decode[Config](raw)
if r.IsFailure() {
    return r.Unwrap() // (Config 零值, err)
}
cfg := r.Value()
use(cfg)
```

### 例子

```go
import (
    "github.com/qianwj/typed/utils/json"
    "github.com/qianwj/typed/adt/result"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}
```

```go
encoded := json.Encode(User{ID: 1, Name: "Ada"})
encoded.IfPresent(func(b []byte) { fmt.Println(string(b)) })

decoded := json.Decode[User](encoded.OrElseGet(func() []byte { return nil }))
name := decoded.Map(func(u User) string { return u.Name }).
    OrElse("<unknown>")
```

## 与其他包的关系

- `control/match.Eq` 用 `objects.Equals` 作为"等于"语义，所以 `match.Eq(v).Match(x)` 享有同样的 `Equal(T) bool` 分派、nil/空归一化和 typed nil 安全，见 [`control/match`](../control/README-cn.md)。
- `json.Encode` / `json.Decode` 的错误与成功流见 [`adt/result`](../adt/README-cn.md)。
- `objects.Cast` 和 `objects.TryCast` 是 ADT 值类型的类型断言伙伴；`Cast` 早期住在 `adt` 包里，跟 `IsNil`、`Equals` 一起归到 `utils/objects` 后才搬到这里。设计理由见 [`adt`](../adt/README-cn.md)。
- [`utils/objects` 源码](../../utils/objects/) —— `nil_checker.go`、`equals.go`、`cast.go` 及对应 `_test.go`。
- [`utils/json` 源码](../../utils/json/) —— `encoder.go`、`decoder.go` 及对应 `_test.go`。