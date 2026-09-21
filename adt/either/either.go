// Package either provides [Either][L, R] — a tagged-union value type that
// holds exactly one of two values: a Left of type L or a Right of type R.
//
// The conventional reading is "Left = failure, Right = success"; [Right][error, T]
// is the typed equivalent of Go's idiomatic `(T, error)` pair. Constructors
// are [Left] and [Right]; predicates (`IsLeft`, `IsRight`), safe accessors
// (`Left` / `Right` returning [option.Option]), zero-or-fallback variants
// (`LeftOrZero`, `RightOrZero`), and combinators (`MapLeft`, `MapRight`,
// `FlatMapLeft`, `FlatMapRight`, `Fold`) cover the rest.
//
// Either is not an interface, which lets its methods declare their own type
// parameters (`MapLeft[L2]`, `MapRight[R2]`, `FlatMapLeft[L2]`,
// `FlatMapRight[R2]`) under Go 1.27's generic methods.
package either

import (
	"github.com/qianwj/typed/adt/option"
)

// Either[L, R] is a tagged-union value type that holds exactly one
// of two values: a Left of type L or a Right of type R.
//
// An Either is constructed through [Left] or [Right]; the zero
// value of Either holds the zero value of L as a Left. Prefer the
// explicit constructors to make the intended branch clear. Either
// may be copied; copying it does not deep-copy the contained value.
//
// MapLeft / MapRight and FlatMapLeft / FlatMapRight explicitly select
// the branch to transform. The opposite branch passes through unchanged
// without invoking the callback.
// FlatMapRight keeps L fixed while allowing R to change; FlatMapLeft
// keeps R fixed while allowing L to change. Either callback may
// return a Left or a Right.
//
// The conventional reading is "Left = failure, Right = success" —
// for example Right[error, T] is the typed equivalent of Go's
// idiomatic `(T, error)` pair, but with explicit handling instead
// of a hidden zero-value convention. A typical use:
//
//	val, err := compute()
//	if err != nil {
//	    return either.Left[error, int](err)
//	}
//	return either.Right[error, int](val)
//
// Or, building it directly:
//
//	r := either.Right[error, int](42)
//	val := r.Right().Get() // val == 42
//
// # Why a tagged union instead of (T, error)?
//
// Go's `(T, error)` shape is convenient for one-shot call sites
// but awkward once a value has to flow through several
// intermediate functions, because every step has to thread an
// `error` variable and the "is this nil?" check has to be
// repeated. Either keeps both sides first-class so a function
// that may fail in two distinct ways can return:
//
//	either.Either[error, T]   // generic "value or error"
//	either.Either[errA, errB] // two error categories
//	either.Either[T, U]       // "either a T or a U"
//
// and the call site picks the right branch with IsLeft / IsRight
// or the Fold combinator.
//
// # Comparison with Option[T]
//
// Option[T] holds zero or one value of a single type.
// Either[L, R] holds exactly one value, but the value's type
// depends on which side was taken. Option answers "is this
// here?"; Either answers "which of these two is it?".
//
// The safe accessors (Left / Right) return Option[L] /
// Option[R] so call sites can chain with the same combinators
// they already use for Option.
//
// # Comparison with Result[T]
//
// Result[T] (from the [result] subpackage) is the error-channel
// specialisation of Either: every Result is morally an
// `Either[error, T]`. Use whichever fits the call site:
//
//   - **Result[T]** when the Left side is always a standard
//     `error`. You get the (T, error) bridge
//     ([result.Wrap] / [result.Result.Unwrap]) for free, plus
//     error-aware combinators ([result.Result.Recover],
//     [result.Result.MapError]) that have no counterpart here.
//
//   - **Either[L, R]** when you need a general tagged union.
//     Common shapes include `Either[error, T]` to compose with
//     another Either, `Either[A, B]` for two non-error
//     alternatives (e.g., "parsed or raw", "configured or
//     default"), or `Either[errA, errB]` to merge two error
//     categories into one return path.
//
// MapRight / FlatMapRight operate on Right just as Result's
// Map / FlatMap operate on success. MapLeft / FlatMapLeft provide
// the corresponding operations on Left.
// `IsLeft/IsRight`, `MapRight`,
// and `RightOrZero` roughly parallel `Result.IsFailure/IsSuccess`,
// `Result.Map`, and `Result.OrElse`. There is no "Result
// embedded in Either" relationship — they are sibling types,
// and choosing between them is a question of intent, not
// optimisation.
type Either[L, R any] struct {
	left    L
	right   R
	isRight bool
}

// Left returns an Either holding the given Left value. L is the
// "failure" or "first alternative" type by convention; nothing in
// the implementation enforces this, callers are free to flip the
// convention if it suits their domain.
func Left[L, R any](l L) Either[L, R] {
	return Either[L, R]{left: l}
}

// Right returns an Either holding the given Right value. R is the
// "success" or "second alternative" type by convention.
func Right[L, R any](r R) Either[L, R] {
	return Either[L, R]{right: r, isRight: true}
}

// IsLeft reports whether this Either holds a Left value.
func (e Either[L, R]) IsLeft() bool {
	return !e.isRight
}

// IsRight reports whether this Either holds a Right value.
func (e Either[L, R]) IsRight() bool {
	return e.isRight
}

// Left returns the Left value as an [option.Option]. The result is
// present when IsLeft() is true and absent when IsRight() is true.
// Use Fold or the OrZero variant when a zero value is acceptable.
func (e Either[L, R]) Left() option.Option[L] {
	if e.isRight {
		return option.Empty[L]()
	}
	return option.Of(e.left)
}

// Right returns the Right value as an [option.Option]. The result is
// present when IsRight() is true and absent when IsLeft() is true.
func (e Either[L, R]) Right() option.Option[R] {
	if e.isRight {
		return option.Of(e.right)
	}
	return option.Empty[R]()
}

// LeftOrZero returns the Left value, or the zero value of L when
// this Either is Right. Use this when the Left branch is
// informational only and the wrong-side fallback is acceptable.
//
// Prefer Left().Get() / Right().Get() (with an IsLeft / IsRight
// guard) when reading the wrong side would be a programming
// error.
func (e Either[L, R]) LeftOrZero() L {
	if e.isRight {
		var zero L
		return zero
	}
	return e.left
}

// RightOrZero returns the Right value, or the zero value of R when
// this Either is Left.
func (e Either[L, R]) RightOrZero() R {
	if e.isRight {
		return e.right
	}
	var zero R
	return zero
}

// MapLeft applies f to the Left value when this Either is Left and
// returns a new Either with the mapped Left. The Right branch is
// passed through unchanged.
func (e Either[L, R]) MapLeft[L2 any](f func(L) L2) Either[L2, R] {
	if e.isRight {
		return Right[L2, R](e.right)
	}
	return Left[L2, R](f(e.left))
}

// MapRight applies f to the Right value when this Either is Right
// and returns a new Either with the mapped Right. The Left branch
// is passed through unchanged without invoking f.
func (e Either[L, R]) MapRight[R2 any](f func(R) R2) Either[L, R2] {
	if e.isRight {
		return Right[L, R2](f(e.right))
	}
	return Left[L, R2](e.left)
}

// FlatMapLeft applies f to the Left value and returns the Either it
// produces, which may be Left or Right. When this Either is Right,
// its value is passed through unchanged and f is not invoked.
// The Right type stays fixed; the Left type may change.
func (e Either[L, R]) FlatMapLeft[L2 any](f func(L) Either[L2, R]) Either[L2, R] {
	if e.isRight {
		return Right[L2, R](e.right)
	}
	return f(e.left)
}

// FlatMapRight applies f to the Right value and returns the Either it
// produces, which may be Left or Right. When this Either is Left,
// its value is passed through unchanged and f is not invoked.
// The Left type stays fixed; the Right type may change.
func (e Either[L, R]) FlatMapRight[R2 any](f func(R) Either[L, R2]) Either[L, R2] {
	if e.isRight {
		return f(e.right)
	}
	return Left[L, R2](e.left)
}

// Fold applies onLeft when this Either is Left and onRight when it
// is Right, returning the result. Exactly one of the two callbacks
// is invoked; this is the canonical way to consume an Either when
// both branches produce the same result type.
func (e Either[L, R]) Fold[T any](onLeft func(L) T, onRight func(R) T) T {
	if e.isRight {
		return onRight(e.right)
	}
	return onLeft(e.left)
}
