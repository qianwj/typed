package objects

import (
	"fmt"
	"reflect"

	"github.com/qianwj/typed/adt/option"
	"github.com/qianwj/typed/adt/result"
)

// TryCast performs a Go type assertion and reports the outcome as
// an [option.Option][T].
//
// TryCast is the ADT-shaped form of Cast: the same type-assertion
// semantics as Go's built-in `v.(T)`, but the outcome is carried
// as a present/absent Option rather than a panic or a (T, bool)
// pair. Most callers should use Cast when they want to thread the
// outcome through a Result-based chain; TryCast is the right shape
// at two specific call sites:
//
//   - Callers that want to compose the assertion result with the
//     rest of the Option combinators (Map, FlatMap, OrElse,
//     Filter, …) without first unpacking a bool.
//
//   - Callers that want a "value or zero" extraction without paying
//     for the Result allocation that Cast produces.
//
// # Behaviour
//
// TryCast preserves the semantics of Go's standard type assertion:
//
//   - The dynamic type of v equals T exactly (or implements T for
//     an interface target): returns a present Option carrying the
//     asserted value.
//   - Otherwise: returns an absent Option. TryCast does NOT panic
//     on a failed assertion.
//
// TryCast accepts a typed nil: an interface variable whose dynamic
// type is, say, *int and whose value is nil will produce a present
// Option carrying the typed-nil pointer, not an absent Option.
// This matches Go's standard type-assertion semantics, which is the
// property the rest of the project relies on for "present but nil"
// data.
//
// TryCast is not a conversion: an int32 value passed for an int64
// target is not converted, it fails. For an interface target T, v's
// dynamic type must implement T.
//
// # Comparison with Cast
//
// [Cast] is TryCast wrapped in [result.Result][T]. Use Cast when
// the caller wants to thread the outcome through a Result-based
// chain (Map, FlatMap, OrElse, Recover, …); use TryCast when the
// caller wants the present/absent shape. They share the same
// underlying assertion logic — the only difference is the shape
// of the return value.
func TryCast[T any](v any) option.Option[T] {
	value, ok := v.(T)
	if !ok {
		return option.Empty[T]()
	}
	return option.Of(value)
}

// Cast asserts v's dynamic type as T and returns the outcome as a
// [result.Result].
//
// Cast is a thin wrapper over [TryCast]: the assertion itself uses
// Go's standard `v.(T)` syntax, and the Option outcome is folded
// into a Result — present Option becomes success carrying the
// asserted value, absent Option becomes failure carrying a
// descriptive error.
//
// # Behaviour
//
// A matching assertion — v's dynamic type equals T, or implements
// T for an interface target — returns a success Result carrying
// the asserted value. A typed nil interface (e.g. a *int whose
// value is nil) is also a match: the success carries the typed
// nil, which downstream code can distinguish from "absent" via
// `value == nil` after Unwrap.
//
// A mismatched assertion returns a failure Result carrying an
// error that names both the actual dynamic type and the requested
// target. The error message format is:
//
//	objects.Cast: cannot assert <actual> as <target>
//
// where <actual> is the dynamic type of v (or `<nil>` for an
// untyped nil interface) and <target> is the requested T.
//
// Cast does not panic on a failed assertion — that is the entire
// reason to wrap the assertion in a Result instead of using the
// raw `v.(T)` syntax. The only thing Cast does NOT tolerate is
// being passed a value whose type cannot be expressed to reflect
// at all (an unrepresentable type); such inputs would still panic
// from reflect itself, not from Cast's wrapper.
//
// Cast is not a conversion: an int32 value passed for an int64
// target is not converted, it fails. For an interface target T,
// v's dynamic type must implement T.
//
// # Comparison with TryCast
//
// [TryCast] is the present/absent Option form. Use it when the
// caller wants to chain the result with Option combinators or
// extract the value or a zero fallback. Use Cast when the caller
// wants the outcome as a Result so it can compose with Map /
// FlatMap / OrElse / Recover in the same chain.
func Cast[T any](v any) result.Result[T] {
	opt := TryCast[T](v)
	if opt.IsPresent() {
		return result.Success(opt.Get())
	}
	return result.Failure[T](fmt.Errorf("objects.Cast: cannot assert %T as %v", v, reflect.TypeFor[T]()))
}