package execution

import "testing"

// Spec describes one attempt and is immutable after submission.
type Spec struct {
	Name     string
	Decision Decision

	// Bind attaches the native T when Go enters the subtest. It must not
	// run test work or register cleanup.
	Bind func(*testing.T)

	Lifecycle Lifecycle
	Observer  Observer
}
