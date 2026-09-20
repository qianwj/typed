// Package adt provides typed algebraic data types — value types
// that explicitly model "present vs absent", "success vs failure",
// or "this variant vs that variant".
//
// The three ADT types each live in their own subpackage:
//
//   - [option.Option][T] — zero-or-one of a single type. The typed
//     alternative to `(T, bool)`. Lives in the [option] subpackage.
//   - [result.Result][T] — success carrying T, or failure carrying a
//     non-nil error. The typed alternative to `(T, error)`. Lives in
//     the [result] subpackage.
//   - [either.Either][L, R] — exactly one of two values. The general
//     tagged-union primitive. Lives in the [either] subpackage.
//
// The three cross-reference each other in idiomatic ways:
// [result.Result.Option] returns an [option.Option],
// [either.Either.Left] returns an [option.Option], and
// [either.Either.Right] returns an [option.Option]. Splitting them
// into one subpackage each keeps the call sites short
// (`option.Of`, `result.Wrap`, `either.Left[…]`) without an
// import-by-import cross-reference tax.
//
// The dynamic-value helpers that historically lived in this umbrella
// package — [Cast], plus [IsNil] and [TryCast] — moved to the
// [utils/objects] subpackage, where they belong alongside Equals
// and the rest of the reflect-based introspection helpers. The adt
// module now exports no symbols of its own; the package survives as
// the umbrella documentation and the namespace of the three
// subpackages above.
//
// Why a separate module? They are value types, not utilities in
// the same sense as a nil-check helper or a JSON codec; the `adt`
// module gives them a distinct import path so consumers can depend
// on the value types without pulling in unrelated `utils/*` code.
// This module depends only on the Go standard library and the
// `option` / `result` / `either` subpackages in the same module.
package adt
