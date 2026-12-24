package execution

// Observer receives events and the terminal result of one attempt. OnComplete
// runs at most once, after the last OnEvent. Both callbacks are optional and
// may run after Run returns. They must be concurrency-safe and must not perform
// test actions or register cleanup.
type Observer struct {
	OnEvent    func(Event)
	OnComplete func(Result)
}
