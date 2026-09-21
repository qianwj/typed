# `typed/utils` — Typed

[![codecov](https://codecov.io/gh/qianwj/typed/graph/badge.svg?flag=utils)](https://codecov.io/gh/qianwj/typed)

Two subpackages that fit the "general utility" name of the module:

- [`utils/objects`](#utilsobjects) — reflect-based dynamic-value helpers: `IsNil`, `Equals`, `Cast`, `TryCast`. No external dependency beyond `option` and `result` for the ADT-shaped wrappers.
- [`utils/json`](#utilsjson) — `Result`-shaped JSON codec backed by [`encoding/json/v2`](https://pkg.go.dev/encoding/json/v2): `Encode`, `Decode`.

> Part of the **Typed** toolkit. Looking for the Chinese version? See [README-cn.md](./README-cn.md).

## Contents

- [Layout](#layout)
- [`utils/objects`](#utilsobjects)
  - [`IsNil[T]`](#isnilt-value-t-bool)
  - [`Equals[T]`](#equalst-a-b-t-bool)
  - [`Cast[T]` / `TryCast[T]`](#castt--trycastt)
- [`utils/json`](#utilsjson)
  - [`Encode[T]`](#encodet-t-t-opts-jsonoptions-resultresultbyte)
  - [`Decode[T]`](#decodet-data-byte-resultresultt)
  - [Example](#example)
- [See also](#see-also)

## Layout

```text
utils/
├── mod.go (none — package-level docs live in the subpackages)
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

The `utils` Go module exists only as a parent for its two subpackages — there is no top-level `utils` package. Both subpackages are independent Go modules and can be `go get`-ed separately.

## `utils/objects`

Imports: Go standard library, [`adt/option`](../adt), [`adt/result`](../adt).

```go
import "github.com/qianwj/typed/utils/objects"
```

### `IsNil[T any](value T) bool`

Reports whether `value` is nil in the Go sense:

- An untyped nil interface.
- A typed nil: pointer / map / slice / channel / function / interface.
- `int` / `string` / struct / array — never nil; returns `false`.

```go
var p *Foo
objects.IsNil(p)             // true
objects.IsNil(nil)           // true
objects.IsNil((*Foo)(nil))   // true
objects.IsNil([]int(nil))    // true
objects.IsNil(0)             // false
```

`IsNil` is the right primitive for `option.OfNullable` and the typed-nil branches of `objects.Cast` — anywhere the Go type system would let a typed nil hide inside an interface.

### `Equals[T any](a, b T) bool`

A more humane "deep equality" than `reflect.DeepEqual`. Three intentional differences:

1. **Custom `Equal` method dispatch.** If either operand's dynamic type defines a method with signature `func (T) Equal(T) bool`, that method is called **instead of** a recursive walk. The operand whose dynamic type has the `Equal` method is treated as the authoritative source. Both sides are checked, so `Equals(a, b) == Equals(b, a)` when only one side has a custom `Equal` method: that side's method is consulted in both orderings. Types like `time.Time` that do not declare any `Equaler` interface still get picked up — the lookup is by signature shape, not by interface name.

2. **Nil-vs-empty collection normalisation, recursively.** A nil slice and an empty non-nil slice are considered equal at every level (not just the top). The same rule applies to maps. `reflect.DeepEqual` returns `false` for these pairs, which is rarely what callers want.

3. **Nil-safe custom `Equal` methods.** If `Equal` is defined on a pointer receiver and either operand is a typed nil pointer, both-nil returns `true` and exactly-one-nil returns `false` — **without ever calling the nil-receiver method**. This avoids the panic a naive "call `Equal` first, then check nil" implementation would produce.

All other aspects mirror `reflect.DeepEqual`: pointers are followed, structs are compared field by field (including unexported fields), arrays element by element, cyclic structures do not blow the stack.

#### Opting in to a custom `Equal`

Add a method with the exact signature `func (T) Equal(T) bool`. You do **not** need to implement the `objects.Equaler` interface (it is kept for documentation and as a type hint; `Equals` does not require it). Mismatched signatures such as `Equal(Interface) bool` are ignored — `Equals` falls back to the structural walk.

```go
type Vec2 struct{ X, Y int }
func (a Vec2) Equal(b Vec2) bool { return a.X == b.X && a.Y == b.Y }

objects.Equals(Vec2{1, 2}, Vec2{1, 2}) // true (via Equal)
objects.Equals([]int(nil), []int{})    // true (nil-vs-empty normalisation)
```

### `Cast[T]` / `TryCast[T]`

`Cast` and `TryCast` are the typed wrappers around Go's `v.(T)` type assertion. They share the same underlying logic and differ only in the shape of the return value.

#### `TryCast[T any](v any) option.Option[T]`

The present / absent Option form. Composes with `Map`, `FlatMap`, `Filter`, `OrElse`. TryCast is the right shape when the caller wants to chain the assertion result with the rest of the Option combinators, or extract the value or a zero fallback without paying for the Result allocation.

#### `Cast[T any](v any) result.Result[T]`

The success / failure Result form. Composes with `Map`, `Recover`, `OrElse`. Cast is the right shape when the caller wants to thread the outcome through a Result-based chain.

Both functions share the same underlying semantics:

- A matching assertion — v's dynamic type equals T, or implements T for an interface target — produces a success / present outcome carrying the asserted value.
- A mismatched assertion produces an absent Option (TryCast) or a failure Result carrying an error of the form `objects.Cast: cannot assert <actual> as <target>` (Cast).
- A typed nil pointer / slice / map / chan / func / interface is a match: the success carries the typed-nil value, not the zero value of T. This matches Go's built-in `v.(T)` semantics, which is what the rest of the project relies on for "present but nil" data.
- A nil interface fails. Cast never panics.

```go
objects.Cast[int](42).OrElse(0)               // 42
objects.Cast[int64](int32(42)).IsFailure()   // true (not a conversion)
objects.Cast[int](nil).IsFailure()            // true
objects.Cast[*int]((*int)(nil)).IsSuccess()   // true: typed nil succeeds

objects.TryCast[int]("oops").OrElse(0)        // 0 (Option path)
objects.TryCast[int](42).Map(func(n int) int { return n * 2 }).Get() // 84
```

`Cast` is not a conversion: an `int32` value passed for an `int64` target is not converted, it fails. For an interface target T, v's dynamic type must implement T.

## `utils/json`

Imports: Go standard library, [`encoding/json/v2`](https://pkg.go.dev/encoding/json/v2), [`adt/result`](../adt).

```go
import (
    "github.com/qianwj/typed/utils/json"
    "github.com/qianwj/typed/adt/result"
    jsonopts "github.com/go-json-experiment/json/options" // optional
)
```

### `Encode[T any](t T, opts ...json.Options) result.Result[[]byte]`

Serialises a value of type `T` into JSON bytes and returns it as a `Result[[]byte]`:

- **Success:** the JSON byte slice.
- **Failure:** the underlying `encoding/json/v2` error, **unwrapped**. To distinguish JSON errors from other errors, use `errors.Is` / `errors.As` against the v2 error types.

`Encode` is implemented in terms of `result.Wrap` — the `([]byte, error)` pair from `json.Marshal` is wrapped into a `Result` in one call, no `if err != nil` ladder at the call site.

#### Options

The `opts` parameter is a variadic of `encoding/json/v2` options (`jsonopts.Options`). Each option is a property setter; later options override earlier ones. Common cases:

```go
data := json.Encode(value, json.Deterministic(true))
```

v2 options are not v1 `json.Marshal` tags like `MarshalJSON` / `UnmarshalJSON`. v2's options are runtime configuration; tags and `Marshaler` methods remain the standard way to influence what is produced.

#### Round-trip with `Decode`

`Encode` and `Decode` are inverses. A value encoded by `Encode` and then decoded back into the same target type with `Decode` produces an equal value (by Go's `==` on the decoded fields, modulo the JSON marshalling lossiness for channels, functions, and complex numbers). This is the contract the rest of the project relies on; the tests in `encoder_test.go` cover it explicitly.

#### Memory

`Encode` allocates a **fresh `[]byte`** for the encoded value. The caller owns the returned slice and may reuse, pool, or free it as soon as the `Result` is consumed. The input value `t` is read by `json.Marshal` but not retained; it can be mutated as soon as `Encode` returns.

#### HTML escaping

Unlike v1, `encoding/json/v2` does **not** escape HTML by default. A value containing `<`, `>`, or `&` is encoded verbatim. If HTML escaping is required, run the bytes through a separate escaping step or use the v1-style options explicitly.

### `Decode[T any](data []byte) result.Result[T]`

Decodes `data` into a value of type `T` and returns it as a `Result[T]`.

- **Success:** the decoded `T` value.
- **Failure:** the underlying `encoding/json/v2` error, **unwrapped**.

```go
r := json.Decode[Config](raw)
if r.IsFailure() {
    return r.Unwrap() // (zero Config, err)
}
cfg := r.Value()
use(cfg)
```

### Example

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

## See also

- `control/match.Eq` uses `objects.Equals` as its "equal to" semantics, so `match.Eq(v).Match(x)` enjoys the same `Equal(T) bool` dispatch, nil-vs-empty normalisation, and typed-nil safety. See [`control/match`](../control/README.md).
- The error / success flow used by `json.Encode` / `json.Decode` is documented under [`adt/result`](../adt/README.md).
- `objects.Cast` and `objects.TryCast` are the typed-type-assertion companions to the ADT value types; see [`adt`](../adt/README.md) for the broader design rationale (Cast used to live in `adt`; it moved here alongside `IsNil` and `Equals` when the dynamic-value helpers regrouped under `utils/objects`).
- [`utils/objects` source](../../utils/objects/) — `nil_checker.go`, `equals.go`, `cast.go`, and their `_test.go` files.
- [`utils/json` source](../../utils/json/) — `encoder.go`, `decoder.go`, and their `_test.go` files.