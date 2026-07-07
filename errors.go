package mdma

import "fmt"

// Error is implemented by every mdma-specific error type. Use errors.As with
// a concrete type (*SyntaxError, *MissingInputError, etc.), or with this
// interface as a catch-all for "any mdma error".
type Error interface {
	error
	mdmaError()
}

// SyntaxError reports .mdma source that does not conform to the grammar.
type SyntaxError struct{ Message string }

func newSyntaxError(format string, args ...any) *SyntaxError {
	return &SyntaxError{Message: fmt.Sprintf(format, args...)}
}

func (e *SyntaxError) Error() string { return e.Message }
func (*SyntaxError) mdmaError()      {}

// MissingInputError reports a required input (no default) missing at render time.
type MissingInputError struct{ Name string }

func (e *MissingInputError) Error() string { return fmt.Sprintf("MissingInput: %s", e.Name) }
func (*MissingInputError) mdmaError()      {}

// TypeError reports a value whose runtime type doesn't match what's expected.
type TypeError struct{ Expected, Actual string }

func (e *TypeError) Error() string {
	return fmt.Sprintf("TypeError: expected %s, got %s", e.Expected, e.Actual)
}
func (*TypeError) mdmaError() {}

// ReferenceError reports a block or variable reference that couldn't be resolved.
type ReferenceError struct{ Message string }

func (e *ReferenceError) Error() string { return e.Message }
func (*ReferenceError) mdmaError()      {}

// ForwardBlockError reports a reference to a block declared later in the
// file, which hasn't rendered yet.
func ForwardBlockError(name string) *ReferenceError {
	return &ReferenceError{Message: fmt.Sprintf("ReferenceError: block '%s' not yet rendered", name)}
}

// UndefinedError reports a reference to a name that is neither a binding,
// a block, nor a declared input.
func UndefinedError(name string) *ReferenceError {
	return &ReferenceError{Message: fmt.Sprintf("ReferenceError: '%s' is not defined", name)}
}

// FilterError reports a filter applied to a value of the wrong type.
type FilterError struct{ FilterName, ExpectedType string }

func (e *FilterError) Error() string {
	return fmt.Sprintf("FilterError: '%s' expects %s", e.FilterName, e.ExpectedType)
}
func (*FilterError) mdmaError() {}

// DuplicateNameError reports two items in a `multiple:`/`name:` block that
// computed the same name.
type DuplicateNameError struct{ ComputedName, BlockName string }

func (e *DuplicateNameError) Error() string {
	return fmt.Sprintf("DuplicateName: '%s' in block '%s'", e.ComputedName, e.BlockName)
}
func (*DuplicateNameError) mdmaError() {}
