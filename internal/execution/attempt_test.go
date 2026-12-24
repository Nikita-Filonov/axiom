package execution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttemptExecutePanicPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    bool
		after   bool
		release bool
	}{
		{name: "normal"},
		{
			name: "body",
			body: true,
		},
		{
			name:  "after",
			after: true,
		},
		{
			name:    "release",
			release: true,
		},
		{
			name:  "body then after",
			body:  true,
			after: true,
		},
		{
			name:    "body then release",
			body:    true,
			release: true,
		},
		{
			name:    "after then release",
			after:   true,
			release: true,
		},
		{
			name:    "body then after then release",
			body:    true,
			after:   true,
			release: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type panicValue struct{ phase string }
			bodyPanic := &panicValue{phase: "body"}
			afterPanic := &panicValue{phase: "after"}
			releasePanic := &panicValue{phase: "release"}
			var order []string
			var events []EventType
			native := &testing.T{}
			a := &attempt{
				spec: Spec{
					Decision: Decision{Kind: DecisionRun},
					Lifecycle: Lifecycle{
						Around: func(next func()) {
							defer func() { order = append(order, "around exit") }()
							next()
						},
						Body: func() {
							order = append(order, "body")
							if tc.body {
								panic(bodyPanic)
							}
						},
						After: func() {
							order = append(order, "after")
							if tc.after {
								panic(afterPanic)
							}
						},
						Release: func() {
							order = append(order, "release")
							if tc.release {
								panic(releasePanic)
							}
						},
					},
					Observer: Observer{
						OnEvent: func(event Event) { events = append(events, event.Type) },
					},
				},
			}

			var recovered any
			func() {
				defer func() { recovered = recover() }()
				a.execute(native)
			}()

			expectedEvents := []EventType{AttemptStarted}
			switch {
			case tc.release:
				assert.Same(t, releasePanic, recovered)
			case tc.after:
				assert.Same(t, afterPanic, recovered)
			default:
				assert.Nil(t, recovered)
				if tc.body {
					expectedEvents = append(expectedEvents, AttemptPanicRecovered)
				}
				expectedEvents = append(expectedEvents, AttemptExecutionFinished)
			}
			assert.Equal(t, tc.body && !tc.after && !tc.release, native.Failed(), "only a recovered panic is converted to a failure here")
			assert.Equal(t, []string{"body", "after", "release", "around exit"}, order)
			assert.Equal(t, expectedEvents, events)
		})
	}
}

func TestAttemptRejectsRepeatedContinuation(t *testing.T) {
	var events []Event
	var calls int
	spec := Spec{
		Decision: Decision{Kind: DecisionRun},
		Lifecycle: Lifecycle{
			Around: func(next func()) {
				next()
				next()
			},
			Body: func() { calls++ },
		},
		Observer: Observer{
			OnEvent: func(e Event) { events = append(events, e) },
		},
	}

	native := &testing.T{}
	a := &attempt{spec: spec}
	a.execute(native)

	assert.Equal(t, 1, calls)
	assert.True(t, native.Failed())
	require.Len(t, events, 3)
	assert.Equal(t, AttemptPanicRecovered, events[1].Type)
	assert.Contains(t, events[1].Message, "more than once")
}
