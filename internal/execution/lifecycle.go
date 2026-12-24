package execution

// Lifecycle describes the optional callbacks of one attempt. Around may call
// its continuation at most once. A policy skip enters only Around, and an
// exclusion bypasses the entire lifecycle.
type Lifecycle struct {
	Around func(func())

	Before  func()
	Body    func()
	After   func()
	Release func()
}
