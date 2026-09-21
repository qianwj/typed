// Package result provides [Result][T] — the typed alternative to Go's
// `(T, error)` shape.
//
// A Result is either a success carrying a value of type T, or a failure
// carrying a non-nil error. The constructors are [Success], [Failure], and
// [Wrap]; the latter is the bridge from the idiomatic `(T, error)` pair.
// Inspection methods (`IsSuccess`, `IsFailure`, `Value`, `Unwrap`,
// `Error`, `OrElse`, `OrElseGet`, `Recover`) cover access and defaulting.
// Combinators (`Map`, `FlatMap`, `MapError`, `Option`) chain operations
// while short-circuiting on failure.
//
// Result is not an interface, which lets its methods declare their own type
// parameters (`Map[R]`, `FlatMap[R]`) under Go 1.27's generic methods.
package result

import (
	"github.com/qianwj/typed/adt/option"
)

// Result[T] is the outcome of an operation that may fail.
//
// A Result is either a success carrying a value of type T, or a
// failure carrying a non-nil error. The zero value of Result is a
// failure with a nil error; callers should always build results
// through Success / Failure and inspect them through the methods.
//
// Result is meant to be used where the caller wants to thread both
// the value and the error through a chain of combinators (Map,
// FlatMap, OrElse) without writing repeated `if err != nil` blocks.
//
// # Bridge to Option
//
// Result.Option returns an [option.Option][T]: a success becomes a
// present Option, a failure becomes an absent one (and the error
// is dropped). This is the one-way bridge from Result to Option;
// Option is a more general zero-or-one container.
//
// # Bridge from (T, error)
//
// Wrap is the forward bridge from Go's standard `(T, error)`
// shape into Result[T]. It replaces the conventional
//
//	if err != nil { return result.Failure[T](err) }
//	return result.Success(value)
//
// ladder with a single return. Unwrap is the reverse bridge
// (Result[T] → (T, error)), for handing control back to
// ordinary Go error handling at the end of a chain. Wrap and
// Unwrap together make the Result and (T, error) shapes
// interchangeable; the rest of the API is built on top.
//
// Result is not an interface, which lets its methods declare
// their own type parameters (Map[R]) under Go 1.27's generic
// methods.
//
// Why not the standard `(T, error)` shape?
//
//   - An explicit Result makes the call site self-documenting and
//     lets combinators chain without scattering `if err != nil`
//     blocks at every step.
//   - The shape is intentionally simpler than a generic Result[T, E]:
//     the error channel is always a standard error, which keeps the
//     interop with regular Go code free of custom-error boxing.
//
// # Comparison with Either[L, R]
//
// Result[T] is the error-channel specialisation of [Either][L, R]:
// every Result is morally an `Either[error, T]`. The two types
// coexist deliberately:
//
//   - **Result** is opinionated: the Left side is always `error`, the
//     (T, error) bridge ([Wrap] / [Unwrap]) is built in, and the
//     combinators ([Recover], [MapError], [OrElseGet]) speak the
//     standard `error` vocabulary (`errors.Is`, `errors.As`,
//     `fmt.Errorf("%w", ...)`). Use Result when "may fail with an
//     error" is the entire intent — which is most call sites in
//     ordinary Go code.
//
//   - **Either** is the general tagged union: Left and Right can be
//     any types. Use `Either[error, T]` when you want the
//     primitive form (e.g., to compose with another Either that
//     has a non-error Left), or use `Either[A, B]` for non-error
//     pair types like "parsed or raw", "configured or default",
//     or two categories of failure you want to merge into one
//     return path.
//
// The surface overlap is small: `IsSuccess/IsFailure`, `Map`, and
// `Value` roughly parallel `IsRight/IsLeft`, `MapRight`, and
// `Right().Get()`. The combinators unique to Result
// ([Wrap], [Unwrap], [Recover], [MapError], [OrElseGet]) all
// depend on the Left side being a standard `error`, so they have
// no counterpart on Either.
type Result[T any] struct {
	value T
	err   error
}

// Success returns a successful Result carrying value.
func Success[T any](value T) Result[T] {
	return Result[T]{value: value}
}

// Failure returns a failed Result carrying err. Failure panics if
// err is nil; a Result with a nil error must be built via Success.
func Failure[T any](err error) Result[T] {
	if err == nil {
		panic("result.Failure: nil error")
	}
	return Result[T]{err: err}
}

// Wrap builds a Result from a (value, error) pair, the shape
// most Go APIs return. Wrap is the standard adapter for
// turning a `(T, error)` return into a Result[T] without a
// two-line `if err != nil` ladder:
//
//	// Before:
//	profile, err := loadProfile(id)
//	if err != nil {
//	    return result.Failure[Profile](err)
//	}
//	return result.Success(profile)
//
//	// After:
//	profile, err := loadProfile(id)
//	return result.Wrap(profile, err)
//
// The contract is:
//
//   - err == nil: Wrap returns a success carrying value. The
//     success / failure of the result is determined entirely
//     by err; value is stored verbatim in either case.
//   - err != nil: Wrap returns a failure carrying err. The
//     value parameter is stored in the underlying struct but
//     is not reachable through any Result method (Value
//     panics, Unwrap returns the zero value of T, OrElse and
//     friends return their fallback). This means a failure
//     Wrap(v, err) is observationally identical to Wrap(zero, err)
//     — the value parameter is "for success only".
//
// Unlike Failure, Wrap does not panic when err is nil. The
// distinction between Success and Failure is replaced by the
// value of err at the call site:
//
//	// Both produce the same success Result:
//	result.Success(42)
//	result.Wrap(42, nil)
//
//	// Both produce the same failure Result:
//	result.Failure[int](errors.New("x"))
//	result.Wrap(0, errors.New("x"))
//
// Wrap is the right shape for two specific call sites:
//
//   - The end of a `(T, error)` API boundary, where the
//     caller wants to keep going inside a Result-based
//     pipeline (Map, FlatMap, OrElse, ...) instead of
//     returning and unwrapping.
//   - The bridge back from a Result chain to plain Go
//     error handling. The companion Unwrap is the other
//     direction (Result → (T, error)); Wrap is the forward
//     direction ((T, error) → Result).
func Wrap[T any](value T, err error) Result[T] {
	return Result[T]{value: value, err: err}
}

// IsSuccess reports whether the Result is a success.
func (r Result[T]) IsSuccess() bool {
	return r.err == nil
}

// IsFailure reports whether the Result is a failure.
func (r Result[T]) IsFailure() bool {
	return r.err != nil
}

// Value returns the success value.
//
// Value panics if the Result is a failure; the panic value is the
// underlying error. Use Value together with IsSuccess, or prefer
// the OrElse family when the failure branch is expected.
func (r Result[T]) Value() T {
	if r.err != nil {
		panic(r.err)
	}
	return r.value
}

// Error returns the failure error, or nil if the Result is a success.
func (r Result[T]) Error() error {
	return r.err
}

// Unwrap returns the success value and a nil error if r is a
// success, otherwise the zero value of T and the failure error.
//
// Unwrap is the bridge from Result back to Go's standard (T, error)
// return shape. It is the right method to call when a chain of
// combinators ends and the caller wants to hand control back to
// ordinary Go error handling:
//
//	v, err := loadProfile(id).FlatMap(validate).Unwrap()
//	if err != nil {
//	    return fallbackProfile(id)
//	}
//	return v
//
// Unlike Value, Unwrap does not panic on failure: it surfaces the
// error to the caller, who can then decide what to do (log, fall
// back, wrap, return, …) using the full (T, error) vocabulary
// instead of being limited to a single fallback combinator.
func (r Result[T]) Unwrap() (T, error) {
	if r.err != nil {
		var zero T
		return zero, r.err
	}
	return r.value, nil
}

// Option converts a successful Result into a present Option and
// a failed Result into an absent Option. The error is dropped, so
// Option is only appropriate when the caller has already decided
// that the error channel can be discarded.
func (r Result[T]) Option() option.Option[T] {
	if r.err != nil {
		return option.Empty[T]()
	}
	return option.Of(r.value)
}

// OrElse returns the success value if the Result is a success,
// otherwise defaultValue. defaultValue is evaluated eagerly; use
// OrElseGet when it is expensive to compute.
func (r Result[T]) OrElse(defaultValue T) T {
	if r.err == nil {
		return r.value
	}
	return defaultValue
}

// OrElseGet returns the success value if the Result is a success,
// otherwise the result of calling f. f is only invoked on failure.
func (r Result[T]) OrElseGet(f func() T) T {
	if r.err == nil {
		return r.value
	}
	return f()
}

// Recover returns the success value if the Result is a success,
// otherwise the result of calling f with the failure error.
//
// Recover is the error-aware counterpart of OrElse and OrElseGet:
// while OrElse / OrElseGet hand the fallback no information, Recover
// gives the fallback the underlying error so it can decide what
// value to produce:
//
//	v := loadProfile(id).Recover(func(err error) Profile {
//	    if errors.Is(err, ErrNotFound) {
//	        return Profile{}               // missing is a zero profile
//	    }
//	    return Profile{Source: "cache"}   // anything else falls back to cache
//	})
//
// f is only invoked on failure. The success value is returned
// untouched. Unlike Unwrap, Recover always returns a T — it cannot
// re-fail, because that is what Unwrap is for.
func (r Result[T]) Recover(f func(error) T) T {
	if r.err == nil {
		return r.value
	}
	return f(r.err)
}

// Map applies f to the success value if the Result is a success and
// returns a new Result[R] with the result. A failure is propagated
// unchanged and f is not invoked.
//
// Map changes the success type via its own R parameter, which is only
// possible because Result is a concrete generic type.
func (r Result[T]) Map[R any](f func(T) R) Result[R] {
	if r.err != nil {
		return Result[R]{err: r.err}
	}
	return Result[R]{value: f(r.value)}
}

// FlatMap applies f to the success value if the Result is a success
// and returns the Result[R] produced by f. A failure is propagated
// unchanged and f is not invoked.
//
// FlatMap is the natural combinator for "if successful, run a
// function that itself may fail".
func (r Result[T]) FlatMap[R any](f func(T) Result[R]) Result[R] {
	if r.err != nil {
		return Result[R]{err: r.err}
	}
	return f(r.value)
}

// MapError applies f to the error if the Result is a failure and
// returns a new Result with the transformed error. A success is
// returned unchanged and f is not invoked.
//
// MapError is useful for wrapping low-level errors with a higher-level
// description before handing the Result up the call stack:
//
//	result.Failure[int](errors.New("disk full")).
//	    MapError(func(e error) error { return fmt.Errorf("save profile: %w", e) })
func (r Result[T]) MapError(f func(error) error) Result[T] {
	if r.err == nil {
		return r
	}
	return Result[T]{err: f(r.err)}
}
