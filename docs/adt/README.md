# `typed/adt` — Typed

[![codecov](https://codecov.io/gh/qianwj/typed/graph/badge.svg?flag=adt)](https://codecov.io/gh/qianwj/typed)

Typed algebraic data types — value types that explicitly model "present vs absent", "success vs failure", or "this variant vs that variant". The three types now live in their own subpackages; the umbrella `adt` module exists as a namespace and ships only documentation.

- [`option.Option[T]`](../adt/option/README.md) — zero-or-one of a single type. The typed alternative to `(T, bool)`. Lives in `adt/option`.
- [`result.Result[T]`](../adt/result/README.md) — success carrying `T`, or failure carrying a non-nil `error`. The typed alternative to `(T, error)`. Lives in `adt/result`.
- [`either.Either[L, R]`](../adt/either/README.md) — exactly one of two values. The general tagged-union primitive. Lives in `adt/either`.

> Part of the **Typed** toolkit. Looking for the Chinese version? See [README-cn.md](./README-cn.md).

## Contents

- [Layout](#layout)
- [Why three subpackages?](#why-three-subpackages)
- [`option.Option[T]`](#optionalt)
- [`result.Result[T]`](#resultt)
- [`either.Either[L, R]`](#eitherl-r)
- [`objects.Cast[T]` / `objects.TryCast[T]`](#objects-castt--objects-trycastt)
- [Choosing between them](#choosing-between-them)
- [See also](#see-also)

## Layout

```text
adt/
├── mod.go            (package adt) — package doc only; exports no symbols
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

Each value type imports only the Go standard library and `option` (where its `Option()` bridge lives). Either additionally imports `option` for its `Left` / `Right` safe accessors. There are no cycles.

The umbrella `adt` package's only job is to hold the cross-cutting documentation you are reading. Callers should import the subpackages directly:

```go
import (
    "github.com/qianwj/typed/adt/option"
    "github.com/qianwj/typed/adt/result"
    "github.com/qianwj/typed/adt/either"
)
```

## Why three subpackages?

The three types share the same vocabulary (present / absent / success / failure / left / right) and cross-reference each other in idiomatic ways:

- `result.Result.Option()` returns an [`option.Option`](../adt/option/README.md) — a success becomes present, a failure becomes absent.
- `either.Either.Left()` / `either.Either.Right()` return [`option.Option`](../adt/option/README.md) — safe accessors over the tagged union.

Splitting them into one subpackage each keeps the call sites short (`option.Of`, `result.Wrap`, `either.Left[…]`) and avoids the import-by-import cross-reference tax. The dependency direction is one-way and acyclic: `either → option`, `result → option`. The umbrella module exists only to give those three subpackages a shared parent path.

A separate module (`typed/adt`, not `typed/utils/adt`) signals that they are value types, not utilities in the same sense as `objects.IsNil` or a JSON codec — consumers can depend on the value types without pulling in unrelated `utils/*` code.

The dynamic-value introspection helpers that historically lived in this umbrella package — `Cast`, `IsNil`, `TryCast`, `Equals` — moved to [`utils/objects`](../utils/README.md#utilsobjects). See [`objects.Cast[T]` / `objects.TryCast[T]`](#objects-castt--objects-trycastt) below.

## `option.Option[T]`

Lives in [`adt/option`](../adt/option/README.md). `Option[T]` is a container that may or may not hold a value of type `T`. An `Option` is either present (carrying a `T`) or absent (no value). The zero value of `Option` is absent and is equivalent to `option.Empty[T]()`.

`Option` is not an interface, which lets its methods declare their own type parameters (`Map[R]`, `FlatMap[R]`) — a Go 1.27+ generic-method feature.

### Why not `(T, bool)`?

- The call site is self-documenting; combinators chain without scattering `if ok { ... }` blocks at every step.
- `Option` treats value types (`int` / `string` / `struct{}`) and pointer-like types uniformly — it carries an explicit `present` flag instead of relying on a nil check on the value. There is no "is it zero or is it absent" ambiguity for `int`.
- It keeps `result.Result[T]` and other `(T, error)`-shaped combinators decoupled from "is it absent?".

### Construction

| Factory | Semantics |
|---|---|
| `option.Empty[T any]() Option[T]` | Carries no value. The zero value `Option[T]{}` is equivalent. |
| `option.Of[T any](value T) Option[T]` | Carries `value`. **Panics on a typed nil** (e.g. a `nil *Foo` passed as a pointer-typed `T`). |
| `option.OfNullable[T any](value T) Option[T]` | Applies Go's nil semantics: a nil pointer / map / slice / chan / func / interface becomes `Empty`; anything else is treated as `Of(value)`. |
| `option.Wrap[T any](value T, present bool) Option[T]` | Adapts the `(T, bool)` shape most lookups return. `present=true` is equivalent to `Of(value)`; `present=false` is equivalent to `Empty[T]()`. The `value` parameter is stored verbatim but is unreachable through any `Option` method when `present` is false. |

> Pick `Of` vs `OfNullable` based on `T`: value types use `Of`; pointer-like and interface types use `OfNullable`. Pick `Wrap` at the boundary of an API that already returns `(T, bool)`.

### State queries

| Method | Description |
|---|---|
| `IsPresent() bool` | Carries a value. |
| `IsEmpty() bool` | `!IsPresent()`. |

### Value access

| Method | Behaviour when absent |
|---|---|
| `Get() T` | **Panics** ("Get on empty Option"). |
| `OrElse(default T) T` | Returns `default`. `default` is always evaluated. |
| `OrElseGet(f func() T) T` | Returns `f()`. `f` runs only when absent. |
| `OrElseThrow(errMsg string) (T, error)` | Returns `(zero, errors.New(errMsg))` when absent; `(value, nil)` when present. **Does not panic** — the name follows Java's `Option.orElseThrow` convention, adapted to Go's explicit `(T, error)`. |

### Side effects

| Method | Description |
|---|---|
| `IfPresent(f func(T))` | Calls `f` when present; does nothing when absent. |
| `IfPresentOrElse(present func(T), absent func())` | Exactly one of the two callbacks runs. |

### Chained transforms

| Method | Description |
|---|---|
| `Filter(predicate func(T) bool) Option[T]` | Returns this `Option` when present and `predicate(value) == true`; otherwise `Empty`. `predicate` is not called when the receiver is absent. |
| `Map[R](f func(T) R) Option[R]` | Returns `Empty[R]` when absent; **does not call** `f`. |
| `FlatMap[R](f func(T) Option[R]) Option[R]` | **Does not call** `f` when absent. When called, the `Option[R]` returned by `f` is taken as the result. |

### Examples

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
v := empty.OrElseGet(func() int { return compute() }) // compute runs only here
```

## `result.Result[T]`

Lives in [`adt/result`](../adt/result/README.md). `Result[T]` is the outcome of an operation that may fail. A `Result` is either a success carrying a value of type `T`, or a failure carrying a non-nil error.

The zero value of `Result` is a failure with a nil error; callers should always build results through `result.Success` / `result.Failure` and inspect them through the methods.

### Why not `(T, error)`?

- An explicit `Result` makes the call site self-documenting and lets combinators chain without scattering `if err != nil` blocks at every step.
- The shape is intentionally simpler than a generic `Result[T, E]` — the error channel is always a standard `error`, which keeps the interop with regular Go code free of custom-error boxing.

### Construction

| Factory | Semantics |
|---|---|
| `result.Success[T any](value T) Result[T]` | Carries `value`. |
| `result.Failure[T any](err error) Result[T]` | Carries `err`. **Panics on a nil error** — a nil error must go through `Success`. |
| `result.Wrap[T any](value T, err error) Result[T]` | The bridge from Go's idiomatic `(T, error)`. Success when `err == nil`, failure otherwise. `value` is stored verbatim in either case but only reachable through methods on success. |

`Wrap` is the right shape for two specific call sites: the end of a `(T, error)` API boundary where the caller wants to keep going inside a `Result`-based pipeline (Map, FlatMap, OrElse, ...), and the bridge back from a `Result` chain to plain Go error handling.

### State queries

| Method | Description |
|---|---|
| `IsSuccess() bool` | `err == nil`. |
| `IsFailure() bool` | `err != nil`. |

### Value access

| Method | Behaviour on failure |
|---|---|
| `Value() T` | **Panics** with the underlying error. |
| `Unwrap() (T, error)` | Returns `(zero, err)`. Does not panic — surfaces the error to the caller. The reverse bridge of `Wrap`. |
| `Error() error` | Returns the error, or nil on success. |
| `OrElse(default T) T` | Returns `default`. `default` is always evaluated. |
| `OrElseGet(f func() T) T` | Returns `f()`. `f` runs only on failure. |
| `Recover(f func(error) T) T` | Calls `f(err)` on failure, returning its result; the success value is returned untouched. Error-aware fallback. |

### Bridges

| Method | Description |
|---|---|
| `Option() Option[T]` | Success → present `Option`; failure → absent `Option`. The error is dropped — use only when the caller has decided the error channel can be discarded. |

### Chained transforms

| Method | Description |
|---|---|
| `Map[R](f func(T) R) Result[R]` | Returns a failure with the same error when failed; **does not call** `f`. |
| `FlatMap[R](f func(T) Result[R]) Result[R]` | Does not call `f` on failure. When called, the `Result[R]` returned by `f` is taken as the result. |
| `MapError(f func(error) error) Result[T]` | Calls `f(err)` on failure; the success is returned unchanged. Useful for wrapping low-level errors with a higher-level description before handing the `Result` up the call stack. |

### Examples

```go
import "github.com/qianwj/typed/adt/result"

r := result.Wrap(loadProfile(id))
// r is a Result[Profile] that is success if err was nil, failure otherwise.

name := r.Map(func(p Profile) string { return p.Name }).
    Recover(func(err error) string {
        if errors.Is(err, ErrNotFound) {
            return "anonymous"
        }
        return "" // any other error → empty name
    })
```

## `either.Either[L, R]`

Lives in [`adt/either`](../adt/either/README.md). `Either[L, R]` is a tagged-union value type that holds exactly one of two values: a `Left` of type `L` or a `Right` of type `R`. The conventional reading is **"Left = failure, Right = success"** — for example `either.Right[error, T]` is the typed equivalent of Go's idiomatic `(T, error)` pair.

### Why a tagged union?

Go's `(T, error)` shape is convenient for one-shot call sites but awkward once a value has to flow through several intermediate functions: every step has to thread an `error` variable and repeat the nil check. `Either` keeps both sides first-class so a function that may fail in two distinct ways can return `Either[errA, errB]`, or a function may produce one of two value types can return `Either[T, U]`. The call site picks the right branch with `IsLeft` / `IsRight` or the `Fold` combinator.

### Construction

| Factory | Semantics |
|---|---|
| `either.Left[L, R any](l L) Either[L, R]` | Carries `l`. The zero value of `Either` holds the zero value of `L` as a `Left`. |
| `either.Right[L, R any](r R) Either[L, R]` | Carries `r`. |

### Predicates

| Method | Description |
|---|---|
| `IsLeft() bool` | Carries a `Left`. |
| `IsRight() bool` | Carries a `Right`. |

### Safe accessors

| Method | Description |
|---|---|
| `Left() Option[L]` | Present when `IsLeft()`; absent when `IsRight()`. |
| `Right() Option[R]` | Present when `IsRight()`; absent when `IsLeft()`. |
| `LeftOrZero() L` | Returns the `Left` value, or the zero value of `L` when on `Right`. Use when reading the wrong side is harmless. |
| `RightOrZero() R` | Mirror of `LeftOrZero`. |

The safe accessors return `Option` so call sites can chain with the same combinators they already use elsewhere.

### Combinators

`MapLeft` / `MapRight` and `FlatMapLeft` / `FlatMapRight` explicitly select a branch. Each method passes the opposite branch through without invoking its callback. `FlatMapLeft` keeps `R` fixed and allows `L` to change; `FlatMapRight` keeps `L` fixed and allows `R` to change. Either callback may return a `Left` or a `Right`, so chains can switch branches. Use `Fold` to consume both alternatives.

| Method | Description |
|---|---|
| `MapLeft[L2](f func(L) L2) Either[L2, R]` | Calls `f` only on `Left`; the `Right` branch passes through unchanged. |
| `MapRight[R2](f func(R) R2) Either[L, R2]` | Calls `f` only on `Right`; passes `Left` through unchanged. |
| `FlatMapLeft[L2](f func(L) Either[L2, R]) Either[L2, R]` | On `Left`, returns the `Either` produced by `f`; passes `Right` through without calling `f`. |
| `FlatMapRight[R2](f func(R) Either[L, R2]) Either[L, R2]` | On `Right`, returns the `Either` produced by `f`; passes `Left` through without calling `f`. |
| `Fold[T](onLeft func(L) T, onRight func(R) T) T` | Calls exactly one of the two callbacks and returns its result. The canonical "pick the right branch" pattern. |

### Examples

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

Lives in [`utils/objects`](../utils/README.md#utilsobjects). The original `Cast[T]` left the `adt` umbrella when the dynamic-value helpers regrouped under `utils/objects` alongside `IsNil`, `Equals`, and `TryCast`. The umbrella `adt` package now exports no symbols of its own.

```go
import "github.com/qianwj/typed/utils/objects"

objects.Cast[int](42).OrElse(0)               // 42
objects.Cast[int64](int32(42)).IsFailure()   // true
objects.Cast[int](nil).IsFailure()            // true
objects.Cast[*int]((*int)(nil)).IsSuccess()   // true: matching typed nil

objects.TryCast[int]("oops").OrElse(0)        // 0 (Option path)
```

- `objects.TryCast[T](v any) option.Option[T]` — Option-shaped present/absent; composes with `Map`, `OrElse`, `Filter`.
- `objects.Cast[T](v any) result.Result[T]` — Result-shaped success/failure; composes with `Map`, `Recover`, `OrElse`.

A failed assertion returns an error of the form `objects.Cast: cannot assert <actual> as <target>`. A nil interface fails; a matching typed nil succeeds and is preserved (unlike `option.OfNullable`, which treats typed nil as absent). See [`utils/objects`](../utils/README.md#castt--trycastt) for full behaviour, error message format, and comparison with `TryCast`.

## Choosing between them

| Question | Reach for |
| --- | --- |
| May or may not have a value, with no associated failure detail | `option.Option[T]` |
| Always returns a value on success or an error on failure | `result.Result[T]` |
| Two distinct success / failure categories, or two value types | `either.Either[L, R]` |
| Need a typed type-assertion that doesn't panic | `objects.Cast[T]` / `objects.TryCast[T]` |

`Option` is zero-or-one. `Result` is success-or-failure (the failure always carries a standard `error`). `Either` is general — both branches can be any type, including two distinct error types if you want error categorisation beyond a single `error` interface. `Cast` / `TryCast` is the type-assertion wrapper; pick `Cast` to thread the outcome through a Result chain, `TryCast` to compose with Option combinators.

In practice:

- A `Map[K]V.Get(key)` that may miss → `option.Option[V]`.
- A database query that returns a row or errors → `result.Result[Row]`.
- A function that may produce `T` or a configuration error → `either.Either[ConfigError, T]`.
- Reflecting a `any` to a concrete type or interface → `objects.Cast[T]` (Result) or `objects.TryCast[T]` (Option).

## See also

- Every "may be absent" accessor in [`collections`](../collections/README.md) returns `option.Option[T]`: `ArrayList.Get` / `First` / `Last` / `Find` / `MinBy` / `MaxBy`, the `Stack` / `Queue` / `Deque` `Pop` / `Peek` / `Front` / `Back`, and `Stream.First` / `Last` / `Find`.
- [`utils/json`](../utils/README.md#utilsjson) uses `result.Result[T]` for codec return values.
- [`reactivex.Single[T]`](../reactivex/README.md#singlet) / [`reactivex.Maybe[T]`](../reactivex/README.md#maybet) — lazy asynchronous value handles whose producers and Await methods return `result.Result[T]` / `result.Result[option.Option[T]]`. Copies share execution and cached results; empty Maybe completion is `result.Success(option.Empty[T]())`.
- [`utils/objects`](../utils/README.md#utilsobjects) holds the reflect-based introspection helpers: `IsNil`, `Equals`, `Cast`, `TryCast`.