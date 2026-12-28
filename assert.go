package axiom

import "slices"

// AssertType identifies the kind of structured assertion fact.
type AssertType string

// AssertType values identify the assertion recorded by an Assert.
const (
	AssertEqual AssertType = "equal"
	AssertTrue  AssertType = "true"
	AssertFalse AssertType = "false"

	AssertError   AssertType = "error"
	AssertNoError AssertType = "no-error"

	AssertNil    AssertType = "nil"
	AssertNotNil AssertType = "not-nil"
)

// String returns the assertion type name.
func (t AssertType) String() string {
	return string(t)
}

// Assert describes an assertion for runtime sinks. Constructing or emitting
// one does not evaluate a condition or fail a test by itself.
//
// Assert sinks can read typed values with [AssertKey]. Setting a key on a
// copy leaves the original unchanged. JSON and the automatic [EventTypeAssert]
// event omit these values. Assert is not comparable.
type Assert struct {
	Type AssertType

	Message string

	Expected any
	Actual   any

	Error error

	values map[any]any
}

// AssertOption configures an [Assert]. Options run in order. The last setting
// for each field or key wins. Specialized constructors set the assertion
// fields last and clear unused fields. A nil option panics when applied.
type AssertOption func(*Assert)

// NewAssert applies options to an empty [Assert] in the order supplied.
func NewAssert(options ...AssertOption) Assert {
	a := Assert{}
	for _, option := range options {
		option(&a)
	}

	return a
}

// WithAssertType sets the kind of assertion fact.
func WithAssertType(t AssertType) AssertOption {
	return func(a *Assert) { a.Type = t }
}

// WithAssertMessage sets descriptive text for the assertion fact.
func WithAssertMessage(msg string) AssertOption {
	return func(a *Assert) { a.Message = msg }
}

// WithAssertExpected records the expected value without evaluating it.
func WithAssertExpected(v any) AssertOption {
	return func(a *Assert) { a.Expected = v }
}

// WithAssertActual records the observed value without evaluating it.
func WithAssertActual(v any) AssertOption {
	return func(a *Assert) { a.Actual = v }
}

// WithAssertError records an error for an assertion fact.
func WithAssertError(err error) AssertOption {
	return func(a *Assert) { a.Error = err }
}

// NewEqualAssert applies options, then records expected and actual for comparison.
func NewEqualAssert(expected, actual any, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertEqual),
		WithAssertExpected(expected),
		WithAssertActual(actual),
		WithAssertMessage(msg),
		WithAssertError(nil),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewTrueAssert applies options, then records that actual must be true.
func NewTrueAssert(actual bool, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertTrue),
		WithAssertExpected(true),
		WithAssertActual(actual),
		WithAssertMessage(msg),
		WithAssertError(nil),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewFalseAssert applies options, then records that actual must be false.
func NewFalseAssert(actual bool, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertFalse),
		WithAssertExpected(false),
		WithAssertActual(actual),
		WithAssertMessage(msg),
		WithAssertError(nil),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewErrorAssert applies options, then records that err must be non-nil.
func NewErrorAssert(err error, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertError),
		WithAssertExpected(nil),
		WithAssertActual(nil),
		WithAssertMessage(msg),
		WithAssertError(err),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewNoErrorAssert applies options, then records that err must be nil.
func NewNoErrorAssert(err error, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertNoError),
		WithAssertExpected(nil),
		WithAssertActual(nil),
		WithAssertMessage(msg),
		WithAssertError(err),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewNilAssert applies options, then records that actual must be nil.
func NewNilAssert(actual any, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertNil),
		WithAssertExpected(nil),
		WithAssertActual(actual),
		WithAssertMessage(msg),
		WithAssertError(nil),
	}

	return NewAssert(slices.Concat(options, required)...)
}

// NewNotNilAssert applies options, then records that actual must be non-nil.
func NewNotNilAssert(actual any, msg string, options ...AssertOption) Assert {
	required := []AssertOption{
		WithAssertType(AssertNotNil),
		WithAssertExpected(nil),
		WithAssertActual(actual),
		WithAssertMessage(msg),
		WithAssertError(nil),
	}

	return NewAssert(slices.Concat(options, required)...)
}
