# `typed/adt` — Typed

[![codecov](https://codecov.io/gh/qianwj/typed/graph/badge.svg?flag=adt)](https://codecov.io/gh/qianwj/typed)

带类型的代数数据类型 —— 把"存在 / 缺失"、"成功 / 失败"、"这个变体 / 那个变体"显式建模出来的值类型。三种类型现在分别位于各自的子包中；`adt` umbrella 模块仅作为命名空间存在，并只承载文档。

- [`option.Option[T]`](../adt/option/README-cn.md) —— 零或一个单一类型的值，是 `(T, bool)` 的类型化替代。位于 `adt/option`。
- [`result.Result[T]`](../adt/result/README-cn.md) —— 成功时携带 `T`，失败时携带非 nil 的 `error`，是 `(T, error)` 的类型化替代。位于 `adt/result`。
- [`either.Either[L, R]`](../adt/either/README-cn.md) —— 恰好两个值中的一个，是通用的 tagged-union 原语。位于 `adt/either`。

> **Typed** 工具集的一部分。Looking for the English version? See [README.md](./README.md)。

## 目录

- [目录结构](#目录结构)
- [为什么拆成三个子包？](#为什么拆成三个子包)
- [`option.Option[T]`](#optionalt)
- [`result.Result[T]`](#resultt)
- [`either.Either[L, R]`](#eitherl-r)
- [`objects.Cast[T]` / `objects.TryCast[T]`](#objects-castt--objects-trycastt)
- [它们之间怎么选](#它们之间怎么选)
- [与其他包的关系](#与其他包的关系)

## 目录结构

```text
adt/
├── mod.go            (package adt) —— 只承载包文档；不导出任何符号
├── option/
│   ├── option.go     (package option)
│   └── option_test.go (package option, internal)
├── result/
│   ├── result.go     (package result)
│   └── result_test.go (package result, internal)
└── either/
    ├── either.go     (package either)
    └── either_test.go (package either, internal)
```

每个值类型只依赖 Go 标准库和 `option`（`Option()` 桥接在 `option` 包里）。`Either` 还会依赖 `option` 来实现 `Left` / `Right` 安全访问器。整体没有循环依赖。

`adt` umbrella 包的唯一作用就是承载你现在正在读的跨切文档。调用方应该直接导入子包：

```go
import (
    "github.com/qianwj/typed/adt/option"
    "github.com/qianwj/typed/adt/result"
    "github.com/qianwj/typed/adt/either"
)
```

## 为什么拆成三个子包？

三种类型共用同一套词汇（present / absent / success / failure / left / right），并以符合习惯的方式互相引用：

- `result.Result.Option()` 返回一个 [`option.Option`](../adt/option/README-cn.md) —— 成功变成 present，失败变成 absent。
- `either.Either.Left()` / `either.Either.Right()` 返回 [`option.Option`](../adt/option/README-cn.md) —— tagged union 的安全访问器。

把它们各自放进一个子包，调用点会更短（`option.Of`、`result.Wrap`、`either.Left[…]`），也避免了"每次 import 一次"的累计开销。依赖方向是单向、无环的：`either → option`，`result → option`。umbrella 模块存在的意义就是给这三个子包一个共同的父级路径。

把 `adt` 单独做成一个模块（而不是塞到 `typed/utils/adt`），相当于明确表态"这是值类型，不是 `objects.IsNil`、JSON 编解码那种通用工具"—— 消费者依赖值类型时不需要拉进无关的 `utils/*` 代码。

历史上位于这个 umbrella 包里的动态值内省辅助函数 —— `Cast`、`IsNil`、`TryCast`、`Equals` —— 已经搬到 [`utils/objects`](../utils/README-cn.md#utilsobjects)。详见下面的 [`objects.Cast[T]` / `objects.TryCast[T]`](#objects-castt--objects-trycastt) 一节。

## `option.Option[T]`

位于 [`adt/option`](../adt/option/README-cn.md)。`Option[T]` 是一个容器，可能持有类型 `T` 的值，也可能不持有。一个 `Option` 要么是 present（携带一个 `T`），要么是 absent（没有值）。`Option` 的零值就是 absent，等价于 `option.Empty[T]()`。

`Option` 不是 interface，这让它自己的方法可以声明自己的类型参数（`Map[R]`、`FlatMap[R]`）—— 这是 Go 1.27+ 的 generic-method 特性。

### 为什么不直接用 `(T, bool)`？

- 调用点自带说明性；组合子可以链式写下去，不用每步都散落 `if ok { ... }` 分支。
- `Option` 对值类型（`int` / `string` / `struct{}`）和指针类类型一视同仁 —— 它带一个明确的 `present` flag，不依赖对值的 nil 检查。这样 `int` 不会有"到底是零还是缺失"的歧义。
- `result.Result[T]` 之类的 `(T, error)` 形态组合子跟"是否缺失"完全解耦。

### 构造

| 工厂函数 | 语义 |
|---|---|
| `option.Empty[T any]() Option[T]` | 不携带值。`Option[T]{}` 零值与之等价。 |
| `option.Of[T any](value T) Option[T]` | 携带 `value`。**对 typed nil 会 panic**（比如传 `nil *Foo` 当成指针类型 `T`）。 |
| `option.OfNullable[T any](value T) Option[T]` | 按 Go 的 nil 语义处理：nil 指针 / map / slice / chan / func / interface 走 `Empty`；其它情况等价于 `Of(value)`。 |
| `option.Wrap[T any](value T, present bool) Option[T]` | 把 `(T, bool)` 这种 lookup API 返回的形态适配成 `Option[T]`。`present=true` 等价于 `Of(value)`；`present=false` 等价于 `Empty[T]()`。`value` 参数原样存下来，但在 `present` 为 false 时通过任何 `Option` 方法都拿不到。

> `Of` 和 `OfNullable` 按 `T` 选：值类型用 `Of`；指针类 / interface 类型用 `OfNullable`。`Wrap` 用在 API 边界，调用方本来就在返回 `(T, bool)`。

### 状态查询

| 方法 | 说明 |
|---|---|
| `IsPresent() bool` | 是否携带值。 |
| `IsEmpty() bool` | `!IsPresent()`。 |

### 取值

| 方法 | absent 时的行为 |
|---|---|
| `Get() T` | **panic**（"Get on empty Option"）。 |
| `OrElse(default T) T` | 返回 `default`。`default` 总是会被求值。 |
| `OrElseGet(f func() T) T` | 返回 `f()`。`f` 只在 absent 时才运行。 |
| `OrElseThrow(errMsg string) (T, error)` | absent 时返回 `(zero, errors.New(errMsg))`；present 时返回 `(value, nil)`。**不会 panic** —— 命名沿用 Java `Option.orElseThrow` 的惯例，并适配到 Go 显式的 `(T, error)`。 |

### 副作用

| 方法 | 说明 |
|---|---|
| `IfPresent(f func(T))` | present 时调用 `f`；absent 时什么都不做。 |
| `IfPresentOrElse(present func(T), absent func())` | 两个 callback 里恰好一个被调用。 |

### 链式变换

| 方法 | 说明 |
|---|---|
| `Filter(predicate func(T) bool) Option[T]` | 当 present 且 `predicate(value) == true` 时返回自身；否则返回 `Empty`。receiver 为 absent 时不会调用 `predicate`。 |
| `Map[R](f func(T) R) Option[R]` | absent 时返回 `Empty[R]`；**不会调用** `f`。 |
| `FlatMap[R](f func(T) Option[R]) Option[R]` | absent 时**不会调用** `f`。调用时，以 `f` 返回的 `Option[R]` 作为结果。 |

### 例子

```go
import "github.com/qianwj/typed/adt/option"

o := option.OfNullable(findUser(id))
name, err := o.Map(func(u User) string { return u.Name }).
    OrElseThrow("user not found")
if err != nil {
    return err
}
useName(name)
```

```go
opt := option.Of(42)
opt.IfPresent(func(v int) { fmt.Println(v) }) // 42

empty := option.Empty[int]()
v := empty.OrElseGet(func() int { return compute() }) // compute 仅在此运行
```

## `result.Result[T]`

位于 [`adt/result`](../adt/result/README-cn.md)。`Result[T]` 是可能失败的操作的结果。要么是携带类型 `T` 值的成功，要么是携带非 nil error 的失败。

`Result` 的零值是携带 nil error 的失败；调用方应该始终通过 `result.Success` / `result.Failure` 来构造，通过方法来检查。

### 为什么不直接用 `(T, error)`？

- 用显式的 `Result` 让调用点自带说明性，组合子可以链式写下去，不用每步散落 `if err != nil` 分支。
- 这个形态刻意做得比泛型的 `Result[T, E]` 更简单 —— error 通道永远是标准 `error`，跟普通 Go 代码互操作时不需要为自定义错误做装箱。

### 构造

| 工厂函数 | 语义 |
|---|---|
| `result.Success[T any](value T) Result[T]` | 携带 `value`。 |
| `result.Failure[T any](err error) Result[T]` | 携带 `err`。**err 为 nil 时会 panic** —— nil error 只能通过 `Success` 构造。 |
| `result.Wrap[T any](value T, err error) Result[T]` | Go 惯用 `(T, error)` 到 `Result[T]` 的正向桥。`err == nil` 时为成功，否则为失败。`value` 两种情况下都原样存储，但只有成功时才能通过方法取出。 |

`Wrap` 用在两类调用点：`(T, error)` API 边界上希望继续走 `Result` 管道（Map / FlatMap / OrElse 等）；以及从 `Result` 链回到普通 Go 错误处理的桥。

### 状态查询

| 方法 | 说明 |
|---|---|
| `IsSuccess() bool` | `err == nil`。 |
| `IsFailure() bool` | `err != nil`。 |

### 取值

| 方法 | 失败时的行为 |
|---|---|
| `Value() T` | **panic** 并附上底层 error。 |
| `Unwrap() (T, error)` | 返回 `(zero, err)`。不会 panic —— 把 error 抛给调用方。是 `Wrap` 的反向桥。 |
| `Error() error` | 返回 error；成功时返回 nil。 |
| `OrElse(default T) T` | 返回 `default`。`default` 总是会被求值。 |
| `OrElseGet(f func() T) T` | 返回 `f()`。`f` 只在失败时才运行。 |
| `Recover(f func(error) T) T` | 失败时调用 `f(err)` 并返回其结果；成功值原样返回。错误感知的 fallback。 |

### 桥

| 方法 | 说明 |
|---|---|
| `Option() Option[T]` | 成功 → present `Option`；失败 → absent `Option`。error 被丢弃 —— 仅当调用方已经决定可以丢掉错误通道时使用。 |

### 链式变换

| 方法 | 说明 |
|---|---|
| `Map[R](f func(T) R) Result[R]` | 失败时返回携带同一 error 的失败结果；**不会调用** `f`。 |
| `FlatMap[R](f func(T) Result[R]) Result[R]` | 失败时不会调用 `f`。调用时，以 `f` 返回的 `Result[R]` 作为结果。 |
| `MapError(f func(error) error) Result[T]` | 失败时调用 `f(err)`；成功原样返回。常用于在把 `Result` 抛到上层之前给底层错误套一层描述。 |

### 例子

```go
import "github.com/qianwj/typed/adt/result"

r := result.Wrap(loadProfile(id))
// r 是 Result[Profile]：err 为 nil 时成功，否则失败。

name := r.Map(func(p Profile) string { return p.Name }).
    Recover(func(err error) string {
        if errors.Is(err, ErrNotFound) {
            return "anonymous"
        }
        return "" // 其它错误 → 空名
    })
```

## `either.Either[L, R]`

位于 [`adt/either`](../adt/either/README-cn.md)。`Either[L, R]` 是一个 tagged-union 值类型，恰好持有两个值中的一个：类型 `L` 的 `Left`，或类型 `R` 的 `Right`。约定俗成的读法是 **"Left = 失败，Right = 成功"** —— 比如 `either.Right[error, T]` 就对应 Go 惯用的 `(T, error)` 对。

### 为什么要 tagged union？

Go 的 `(T, error)` 形态用在一处调用很顺手，但只要这个值要在多处中间函数之间穿梭就会变别扭：每一步都要带着一个 `error` 变量，还要重复 nil 检查。`Either` 把两侧都当成一等公民，于是可能以两种不同方式失败的函数可以返回 `Either[errA, errB]`，可能产出两种类型之一的函数可以返回 `Either[T, U]`。调用点用 `IsLeft` / `IsRight` 或 `Fold` 组合子挑分支。

### 构造

| 工厂函数 | 语义 |
|---|---|
| `either.Left[L, R any](l L) Either[L, R]` | 携带 `l`。`Either` 的零值是 `L` 零值的 `Left`。 |
| `either.Right[L, R any](r R) Either[L, R]` | 携带 `r`。 |

### 判别

| 方法 | 说明 |
|---|---|
| `IsLeft() bool` | 携带 `Left`。 |
| `IsRight() bool` | 携带 `Right`。 |

### 安全访问器

| 方法 | 说明 |
|---|---|
| `Left() Option[L]` | `IsLeft()` 时 present，`IsRight()` 时 absent。 |
| `Right() Option[R]` | `IsRight()` 时 present，`IsLeft()` 时 absent。 |
| `LeftOrZero() L` | 返回 `Left` 的值；`Right` 时返回 `L` 的零值。读错一侧无害时使用。 |
| `RightOrZero() R` | 与 `LeftOrZero` 对称。 |

安全访问器返回 `Option`，于是调用点可以用跟别处相同的组合子继续链式写下去。

### 组合子

`MapLeft` / `MapRight` 和 `FlatMapLeft` / `FlatMapRight` 显式选择分支。每个方法都会把另一侧原样传下去而不调用它的 callback。`FlatMapLeft` 固定 `R`、允许 `L` 变化；`FlatMapRight` 固定 `L`、允许 `R` 变化。两个 callback 都可以返回 `Left` 或 `Right`，于是链式写法可以跳分支。用 `Fold` 来消费两侧。

| 方法 | 说明 |
|---|---|
| `MapLeft[L2](f func(L) L2) Either[L2, R]` | 只在 `Left` 上调用 `f`；`Right` 分支原样传下去。 |
| `MapRight[R2](f func(R) R2) Either[L, R2]` | 只在 `Right` 上调用 `f`；`Left` 原样传下去。 |
| `FlatMapLeft[L2](f func(L) Either[L2, R]) Either[L2, R]` | 在 `Left` 上返回 `f` 产出的 `Either`；`Right` 不调用 `f` 直接传下去。 |
| `FlatMapRight[R2](f func(R) Either[L, R2]) Either[L, R2]` | 在 `Right` 上返回 `f` 产出的 `Either`；`Left` 不调用 `f` 直接传下去。 |
| `Fold[T](onLeft func(L) T, onRight func(R) T) T` | 恰好调用两个 callback 之一并返回其结果。"挑对分支"的规范组合子。 |

### 例子

```go
import "github.com/qianwj/typed/adt/either"

result := either.Right[error, int](42)
val := result.Right().Get() // val == 42
```

```go
result := divide(10, 2)
msg := result.Fold(
    func(e error) string { return "err: " + e.Error() },
    func(n int) string { return fmt.Sprintf("val: %d", n) },
)
```

```go
result := either.Left[string, int]("missing").
    FlatMapLeft(func(problem string) either.Either[error, int] {
        if problem == "missing" {
            return either.Right[error, int](21)
        }
        return either.Left[error, int](errors.New(problem))
    }).
    FlatMapRight(func(n int) either.Either[error, string] {
        return either.Right[error, string](fmt.Sprintf("value: %d", n*2))
    })
fmt.Println(result.Right().Get()) // value: 42
```

## `objects.Cast[T]` / `objects.TryCast[T]`

位于 [`utils/objects`](../utils/README-cn.md#utilsobjects)。最初的 `Cast[T]` 在动态值辅助函数被重新归到 `utils/objects`（与 `IsNil`、`Equals`、`TryCast` 同处）时离开了 `adt` umbrella。`adt` umbrella 包本身现在不导出任何符号。

```go
import "github.com/qianwj/typed/utils/objects"

objects.Cast[int](42).OrElse(0)               // 42
objects.Cast[int64](int32(42)).IsFailure()   // true
objects.Cast[int](nil).IsFailure()            // true
objects.Cast[*int]((*int)(nil)).IsSuccess()   // true: 类型匹配的 typed nil

objects.TryCast[int]("oops").OrElse(0)        // 0（Option 路径）
```

- `objects.TryCast[T](v any) option.Option[T]` —— present / absent 的 Option 形态；可与 `Map`、`OrElse`、`Filter` 链式组合。
- `objects.Cast[T](v any) result.Result[T]` —— success / failure 的 Result 形态；可与 `Map`、`Recover`、`OrElse` 链式组合。

失败的断言返回形式为 `objects.Cast: cannot assert <actual> as <target>` 的 error。nil 接口失败；类型匹配的 typed nil 成功且原样保留（不像 `option.OfNullable` 把 typed nil 当成 absent）。完整行为、错误消息格式、与 `TryCast` 的对比见 [`utils/objects`](../utils/README-cn.md#castt--trycastt)。

## 它们之间怎么选

| 问题 | 用 |
| --- | --- |
| 可能有一个值或没有，没有关联的失败原因 | `option.Option[T]` |
| 总是成功时返回值、失败时返回错误 | `result.Result[T]` |
| 两种不同的成功 / 失败分类，或两个值类型 | `either.Either[L, R]` |
| 需要不会 panic 的类型化类型断言 | `objects.Cast[T]` / `objects.TryCast[T]` |

`Option` 是零或一。`Result` 是成功或失败（失败必然带标准 `error`）。`Either` 通用 —— 两侧可以是任意类型，包括两种不同 error 类型做错误分类的场景。`Cast` / `TryCast` 是类型断言的包装；要走 Result 链选 `Cast`，要跟 Option 组合子组合选 `TryCast`。

实践示例：

- `Map[K]V.Get(key)` 可能未命中 → `option.Option[V]`。
- 数据库查询返回一行或出错 → `result.Result[Row]`。
- 可能产出 `T` 或一个 config error 的函数 → `either.Either[ConfigError, T]`。
- 把 `any` 反射成具体类型或 interface → `objects.Cast[T]`（Result）或 `objects.TryCast[T]`（Option）。

## 与其他包的关系

- [`collections`](../collections/README-cn.md) 里所有"可能缺失"的访问器都返回 `option.Option[T]`：`ArrayList.Get` / `First` / `Last` / `Find` / `MinBy` / `MaxBy`，`Stack` / `Queue` / `Deque` 的 `Pop` / `Peek` / `Front` / `Back`，以及 `Stream.First` / `Last` / `Find`。
- [`utils/json`](../utils/README-cn.md#utilsjson) 用 `result.Result[T]` 作为编解码返回值。
- [`reactivex.Single[T]`](../reactivex/README-cn.md#singlet) / [`reactivex.Maybe[T]`](../reactivex/README-cn.md#maybet) —— 懒求值的异步值句柄，其生成器和 `Await` 方法返回 `result.Result[T]` / `result.Result[option.Option[T]]`。副本共享执行与缓存结果；空 Maybe 完成是 `result.Success(option.Empty[T]())`。
- [`utils/objects`](../utils/README-cn.md#utilsobjects) 持有基于反射的内省辅助函数：`IsNil`、`Equals`、`Cast`、`TryCast`。