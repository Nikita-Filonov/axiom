package axiom

import (
	"fmt"
	"slices"
	"time"
)

// Event records a raw execution fact for runtime event sinks. Use [AttemptOutcome]
// for the final test status.
type Event struct {
	// Time is filled by NewEvent in RFC3339Nano format when omitted.
	Time string `json:"time,omitempty"`
	// Name optionally identifies the step, fixture, or resource involved.
	Name string `json:"name,omitempty"`
	// Type identifies the fact or lifecycle transition.
	Type EventType `json:"type"`
	// Message holds optional text associated with the event.
	Message string `json:"message,omitempty"`
	// Context identifies the emitting case and attempt, when available.
	Context EventContext `json:"context,omitzero"`
	// Attributes holds typed values for Go sinks and is omitted from JSON.
	Attributes EventAttributes `json:"-"`
}

// EventOption configures an Event built by NewEvent.
type EventOption func(*Event)

// NewEvent returns an Event of eventType, assigning the current time unless
// an option supplies one.
func NewEvent(eventType EventType, options ...EventOption) Event {
	e := Event{Type: eventType}
	for _, option := range options {
		option(&e)
	}

	e.normalize()
	return e
}

// WithEventTime sets the event timestamp. NewEvent replaces an empty value with
// the current time.
func WithEventTime(t string) EventOption {
	return func(e *Event) { e.Time = t }
}

// WithEventName sets the optional step, fixture, or resource name.
func WithEventName(name string) EventOption {
	return func(e *Event) { e.Name = name }
}

// WithEventMessage formats message as text for Event.Message.
func WithEventMessage(message any) EventOption {
	return func(e *Event) { e.Message = fmt.Sprint(message) }
}

// WithEventAttributes copies the option list and merges the group into an event.
// The last value for each key wins, both within a group and across groups.
// An empty group has no effect. A nil option panics when the group is applied.
func WithEventAttributes(options ...EventAttributeOption) EventOption {
	snapshot := slices.Clone(options)
	return func(e *Event) {
		e.Attributes = e.Attributes.with(snapshot...)
	}
}

// newLogEvent records a structured log as a raw event.
func newLogEvent(l Log) Event {
	return NewEvent(
		EventTypeLog,
		WithEventName(l.Level.String()),
		WithEventMessage(l.Text),
	)
}

// newAssertEvent records an assertion as a raw event.
func newAssertEvent(a Assert) Event {
	return NewEvent(
		EventTypeAssert,
		WithEventName(a.Type.String()),
		WithEventMessage(a.Message),
	)
}

// newArtefactEvent records an artefact as a raw event.
func newArtefactEvent(a Artefact) Event {
	return NewEvent(
		EventTypeArtefact,
		WithEventName(a.Type.String()),
		WithEventMessage(a.Name),
	)
}

// normalize fills an empty Time with the current RFC3339Nano timestamp.
func (e *Event) normalize() {
	if e.Time == "" {
		e.Time = time.Now().Format(time.RFC3339Nano)
	}
}
