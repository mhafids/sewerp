package model

import (
	"strings"
	"testing"
)

func TestRegisterEnumAndLookup(t *testing.T) {
	RegisterEnum("test.values", "alpha", "beta", "alpha")

	values, ok := EnumValues("test.values")
	if !ok {
		t.Fatal("expected enum to be registered")
	}
	if got, want := strings.Join(values, ","), "alpha,beta"; got != want {
		t.Fatalf("values = %q, want %q (duplicates removed, order preserved)", got, want)
	}
	if !IsEnumValue("test.values", "beta") {
		t.Fatal("expected beta to be allowed")
	}
	if IsEnumValue("test.values", "gamma") {
		t.Fatal("expected gamma to be rejected")
	}
	if IsEnumValue("test.unknown", "alpha") {
		t.Fatal("unknown enum keys must reject every value")
	}
}

func TestRegisterEnumSameValuesIsIdempotent(t *testing.T) {
	RegisterEnum("test.idempotent", "one", "two")
	RegisterEnum("test.idempotent", "one", "two")
}

func TestRegisterEnumConflictingValuesPanics(t *testing.T) {
	RegisterEnum("test.conflict", "one")
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic when re-registering a key with different values")
		}
	}()
	RegisterEnum("test.conflict", "two")
}

func TestEnumReason(t *testing.T) {
	RegisterEnum("test.reason", "a", "b")
	if got, want := EnumReason("test.reason"), "must be one of: a b"; got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
	if got := EnumReason("test.missing"); !strings.Contains(got, "unknown enum") {
		t.Fatalf("missing key reason = %q", got)
	}
}

func TestEnumValidationTag(t *testing.T) {
	RegisterEnum("test.tag", "red", "green")

	type payload struct {
		Color string `validate:"required,enum=test.tag"`
		Count int    `validate:"omitempty,enum=per_page"`
	}

	validator := NewStrictValidator()

	if prob, bad := validator.ValidateStruct(&payload{Color: "green", Count: 20}); bad {
		t.Fatalf("expected valid payload, got %+v", prob)
	}

	prob, bad := validator.ValidateStruct(&payload{Color: "blue"})
	if !bad {
		t.Fatal("expected invalid color to fail")
	}
	if got, want := prob.InvalidParams[0].Reason, "must be one of: red green"; got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
}
