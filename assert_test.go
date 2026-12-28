package axiom_test

import (
	"errors"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestNewAssert_WithOptions(t *testing.T) {
	err := errors.New("boom")

	a := axiom.NewAssert(
		axiom.WithAssertType(axiom.AssertEqual),
		axiom.WithAssertMessage("values should match"),
		axiom.WithAssertExpected(1),
		axiom.WithAssertActual(2),
		axiom.WithAssertError(err),
	)

	assert.Equal(t, axiom.AssertEqual, a.Type)
	assert.Equal(t, "values should match", a.Message)
	assert.Equal(t, 1, a.Expected)
	assert.Equal(t, 2, a.Actual)
	assert.Equal(t, err, a.Error)
}

func TestAssertTypeString(t *testing.T) {
	assert.Equal(t, "equal", axiom.AssertEqual.String())
}

func TestNewAssert_Empty(t *testing.T) {
	a := axiom.NewAssert()

	assert.Empty(t, a.Type)
	assert.Empty(t, a.Message)
	assert.Nil(t, a.Expected)
	assert.Nil(t, a.Actual)
	assert.Nil(t, a.Error)
}

func TestNewAssert_LastOptionWins(t *testing.T) {
	a := axiom.NewAssert(
		axiom.WithAssertType(axiom.AssertEqual),
		axiom.WithAssertActual(500),
		axiom.WithAssertType(axiom.AssertTrue),
		axiom.WithAssertActual(true),
	)

	assert.Equal(t, axiom.AssertTrue, a.Type)
	assert.Equal(t, true, a.Actual)
}

func TestNewAssert_NilOptionPanics(t *testing.T) {
	assert.Panics(t, func() { axiom.NewAssert(nil) })
	assert.Panics(t, func() { axiom.NewTrueAssert(true, "check", nil) })
}

func TestNewEqualAssert_PreservesCallerOptions(t *testing.T) {
	severity := axiom.NewAssertKey[string]("example.severity")
	options := []axiom.AssertOption{
		axiom.WithAssertMessage("fallback"),
		axiom.WithAssertType(axiom.AssertTrue),
		axiom.WithAssertExpected(true),
		axiom.WithAssertActual(false),
		axiom.WithAssertError(nil),
		severity.Value("critical"),
	}
	before := axiom.NewAssert(options...)

	// The constructor must leave the unused tail of the slice intact.
	check := axiom.NewEqualAssert(nil, nil, "", options[:1]...)
	assert.Empty(t, check.Message)
	assert.Equal(t, before, axiom.NewAssert(options...))
}

func TestNewEqualAssert_PreservesNilOperands(t *testing.T) {
	var actual *int
	check := axiom.NewEqualAssert(
		nil, actual, "response",
		axiom.WithAssertExpected(42),
		axiom.WithAssertActual(42),
	)

	assert.Nil(t, check.Expected)
	assert.Equal(t, (*int)(nil), check.Actual)
}

func TestAssertConstructors_RequiredFieldsTakePrecedence(t *testing.T) {
	severity := axiom.NewAssertKey[string]("example.severity")
	options := []axiom.AssertOption{
		axiom.WithAssertType("custom"),
		axiom.WithAssertMessage("other"),
		axiom.WithAssertExpected(500),
		axiom.WithAssertActual(200),
		axiom.WithAssertError(errors.New("other")),
		severity.Value("minor"),
		severity.Value("critical"),
	}

	err := errors.New("request failed")
	for _, tc := range []struct {
		kind     axiom.AssertType
		input    axiom.Assert
		expected any
		actual   any
		err      error
	}{
		{axiom.AssertEqual, axiom.NewEqualAssert(200, 500, "check", options...), 200, 500, nil},
		{axiom.AssertTrue, axiom.NewTrueAssert(false, "check", options...), true, false, nil},
		{axiom.AssertFalse, axiom.NewFalseAssert(true, "check", options...), false, true, nil},
		{axiom.AssertError, axiom.NewErrorAssert(err, "check", options...), nil, nil, err},
		{axiom.AssertNoError, axiom.NewNoErrorAssert(nil, "check", options...), nil, nil, nil},
		{axiom.AssertNil, axiom.NewNilAssert(nil, "check", options...), nil, nil, nil},
		{axiom.AssertNotNil, axiom.NewNotNilAssert(42, "check", options...), nil, 42, nil},
	} {
		t.Run(tc.kind.String(), func(t *testing.T) {
			assert.Equal(t, tc.kind, tc.input.Type)
			assert.Equal(t, "check", tc.input.Message)
			assert.Equal(t, tc.expected, tc.input.Expected)
			assert.Equal(t, tc.actual, tc.input.Actual)
			assert.Equal(t, tc.err, tc.input.Error)
			assert.Equal(t, "critical", severity.Get(tc.input))
		})
	}
}

func TestNewEqualAssert(t *testing.T) {
	a := axiom.NewEqualAssert(10, 20, "ids must match")

	assert.Equal(t, axiom.AssertEqual, a.Type)
	assert.Equal(t, "ids must match", a.Message)
	assert.Equal(t, 10, a.Expected)
	assert.Equal(t, 20, a.Actual)
	assert.Nil(t, a.Error)
}

func TestNewTrueAssert(t *testing.T) {
	a := axiom.NewTrueAssert(true, "condition should be true")

	assert.Equal(t, axiom.AssertTrue, a.Type)
	assert.Equal(t, "condition should be true", a.Message)
	assert.Equal(t, true, a.Expected)
	assert.Equal(t, true, a.Actual)
	assert.Nil(t, a.Error)
}

func TestNewFalseAssert(t *testing.T) {
	a := axiom.NewFalseAssert(false, "condition should be false")

	assert.Equal(t, axiom.AssertFalse, a.Type)
	assert.Equal(t, "condition should be false", a.Message)
	assert.Equal(t, false, a.Expected)
	assert.Equal(t, false, a.Actual)
	assert.Nil(t, a.Error)
}

func TestNewErrorAssert(t *testing.T) {
	err := errors.New("failed")

	a := axiom.NewErrorAssert(err, "operation should fail")

	assert.Equal(t, axiom.AssertError, a.Type)
	assert.Equal(t, "operation should fail", a.Message)
	assert.Equal(t, err, a.Error)
	assert.Nil(t, a.Expected)
	assert.Nil(t, a.Actual)
}

func TestNewNoErrorAssert(t *testing.T) {
	err := errors.New("ignored")

	a := axiom.NewNoErrorAssert(err, "operation should not fail")

	assert.Equal(t, axiom.AssertNoError, a.Type)
	assert.Equal(t, "operation should not fail", a.Message)
	assert.Equal(t, err, a.Error)
	assert.Nil(t, a.Expected)
	assert.Nil(t, a.Actual)
}

func TestNewNilAssert(t *testing.T) {
	var v any = nil

	a := axiom.NewNilAssert(v, "value must be nil")

	assert.Equal(t, axiom.AssertNil, a.Type)
	assert.Equal(t, "value must be nil", a.Message)
	assert.Equal(t, v, a.Actual)
	assert.Nil(t, a.Expected)
	assert.Nil(t, a.Error)
}

func TestNewNotNilAssert(t *testing.T) {
	v := 123

	a := axiom.NewNotNilAssert(v, "value must exist")

	assert.Equal(t, axiom.AssertNotNil, a.Type)
	assert.Equal(t, "value must exist", a.Message)
	assert.Equal(t, v, a.Actual)
	assert.Nil(t, a.Expected)
	assert.Nil(t, a.Error)
}
