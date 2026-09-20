package objects_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/qianwj/typed/utils/objects"
)

// TestTryCastSuccess mirrors Cast's success path through the
// Option shape: a matching assertion produces a present Option
// carrying the asserted value verbatim.
func TestTryCastSuccess(t *testing.T) {
	for _, want := range []int{0, 42} {
		got := objects.TryCast[int](want)
		if got.IsEmpty() || got.Get() != want {
			t.Fatalf("TryCast[int](%d) = %v, want present %d", want, got, want)
		}
	}
	buf := new(bytes.Buffer)
	got := objects.TryCast[io.Reader](buf)
	if got.IsEmpty() || got.Get() != buf {
		t.Fatalf("TryCast[io.Reader] lost implementing value: %v", got)
	}
}

// TestTryCastFailure covers the Option-shaped failure cases. Any
// mismatch — wrong concrete type, distinct named type, nil
// interface, typed-nil pointer that doesn't satisfy the target —
// produces an absent Option, and TryCast never panics.
func TestTryCastFailure(t *testing.T) {
	type count int
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"wrong type", "42"},
		{"numeric conversion", int32(42)},
		{"distinct named type", count(42)},
		{"nil interface", nil},
		{"wrong typed nil", (*int)(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := objects.TryCast[int](tc.value)
			if !got.IsEmpty() {
				t.Fatalf("TryCast[int](%v) = %v, want absent", tc.value, got)
			}
		})
	}
	if !objects.TryCast[io.Reader](42).IsEmpty() {
		t.Fatal("TryCast[io.Reader](42) should be absent")
	}
	if !objects.TryCast[any](nil).IsEmpty() {
		t.Fatal("TryCast[any](nil) must be absent — there is no dynamic type to match")
	}
}

// TestTryCastTypedNilSuccess confirms that a typed nil pointer
// produces a present Option carrying the typed-nil value (not the
// zero value of T). This matches Go's built-in type-assertion
// semantics, which is the property the rest of the project relies
// on for "present but nil" data.
func TestTryCastTypedNilSuccess(t *testing.T) {
	var pointer *bytes.Buffer
	if got := objects.TryCast[*bytes.Buffer](pointer); got.IsEmpty() || got.Get() != nil {
		t.Fatalf("typed nil pointer should be present carrying nil: %v", got)
	}
	if got := objects.TryCast[io.Reader](pointer); got.IsEmpty() || got.Get() != pointer {
		t.Fatalf("typed nil implementing an interface should be present: %v", got)
	}
	if got := objects.TryCast[any](pointer); got.IsEmpty() || got.Get() != pointer {
		t.Fatalf("typed nil dynamic type should be retained: %v", got)
	}
	var values []int
	if got := objects.TryCast[[]int](values); got.IsEmpty() || got.Get() != nil {
		t.Fatalf("typed nil slice should be present carrying nil: %v", got)
	}
}

// TestTryCastComposesWithOptionCombinators confirms that TryCast's
// Option return value participates in the standard Option chain.
// Map transforms the asserted value; Filter can reject it; OrElse
// provides a fallback.
func TestTryCastComposesWithOptionCombinators(t *testing.T) {
	t.Run("Map transforms success", func(t *testing.T) {
		got := objects.TryCast[int](42).Map(func(n int) int { return n * 2 })
		if got.IsEmpty() || got.Get() != 84 {
			t.Fatalf("Map after TryCast: got %v, want present 84", got)
		}
	})
	t.Run("Map on absent leaves it absent", func(t *testing.T) {
		called := false
		got := objects.TryCast[int]("oops").Map(func(n int) int {
			called = true
			return n
		})
		if !got.IsEmpty() {
			t.Fatal("Map after failed TryCast: should be absent")
		}
		if called {
			t.Fatal("f must not run on absent")
		}
	})
	t.Run("OrElse supplies fallback", func(t *testing.T) {
		if v := objects.TryCast[int]("oops").OrElse(99); v != 99 {
			t.Fatalf("OrElse on absent: got %d, want 99", v)
		}
		if v := objects.TryCast[int](42).OrElse(99); v != 42 {
			t.Fatalf("OrElse on present: got %d, want 42", v)
		}
	})
}

// TestCastSuccess confirms that a matching type assertion produces
// a success Result carrying the asserted value. The success path
// of Cast is the same as TryCast's success path, modulo the
// Result wrapper.
func TestCastSuccess(t *testing.T) {
	for _, want := range []int{0, 42} {
		got := objects.Cast[int](want)
		if got.IsFailure() || got.Value() != want {
			t.Fatalf("Cast[int](%d) = %v", want, got)
		}
	}
	buf := new(bytes.Buffer)
	got := objects.Cast[io.Reader](buf)
	if got.IsFailure() || got.Value() != buf {
		t.Fatalf("Cast[io.Reader] lost implementing value: %v", got)
	}
}

// TestCastFailure covers the Result-shaped failure cases. A failed
// assertion returns a failure Result whose error names both the
// actual dynamic type and the requested target, and Cast never
// panics.
func TestCastFailure(t *testing.T) {
	type count int
	for _, tc := range []struct {
		name       string
		value      any
		actualType string
	}{
		{"wrong type", "42", "string"},
		{"numeric conversion", int32(42), "int32"},
		{"distinct named type", count(42), "objects_test.count"},
		{"nil interface", nil, "<nil>"},
		{"wrong typed nil", (*int)(nil), "*int"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := objects.Cast[int](tc.value)
			value, err := got.Unwrap()
			if !got.IsFailure() || err == nil || value != 0 {
				t.Fatalf("Cast[int](%v) = %v, want failure", tc.value, got)
			}
			if !strings.Contains(err.Error(), tc.actualType) || !strings.Contains(err.Error(), "as int") {
				t.Fatalf("error missing source or target type: %v", err)
			}
		})
	}
	got := objects.Cast[io.Reader](42)
	if got.IsSuccess() || !strings.Contains(got.Error().Error(), "io.Reader") {
		t.Fatalf("interface target missing from failure: %v", got)
	}
	if got := objects.Cast[any](nil); got.IsSuccess() {
		t.Fatal("nil interface must fail even when T is any")
	}
}

// TestCastTypedNilSuccess confirms that a typed nil pointer
// succeeds at Cast, just as it does at TryCast. The success Result
// carries the typed nil, not the zero value of T — callers that
// distinguish "present but nil" from "absent" rely on this.
func TestCastTypedNilSuccess(t *testing.T) {
	var pointer *bytes.Buffer
	if got := objects.Cast[*bytes.Buffer](pointer); got.IsFailure() || got.Value() != nil {
		t.Fatalf("typed nil pointer should succeed: %v", got)
	}
	if got := objects.Cast[io.Reader](pointer); got.IsFailure() || got.Value() != pointer {
		t.Fatalf("typed nil implementing an interface should succeed: %v", got)
	}
	if got := objects.Cast[any](pointer); got.IsFailure() || got.Value() != pointer {
		t.Fatalf("typed nil dynamic type should be retained: %v", got)
	}
	var values []int
	if got := objects.Cast[[]int](values); got.IsFailure() || got.Value() != nil {
		t.Fatalf("typed nil slice should succeed: %v", got)
	}
}

// TestCastErrorMessageFormat locks down the error-message shape.
// Downstream callers grep for both the actual-type and target-type
// substrings, and the prefix "objects.Cast" — changing the format
// would break them silently.
func TestCastErrorMessageFormat(t *testing.T) {
	err := objects.Cast[int]("oops").Error()
	if err == nil {
		t.Fatal("expected failure error")
	}
	for _, want := range []string{"objects.Cast", "string", "int"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q missing %q", err, want)
		}
	}
}