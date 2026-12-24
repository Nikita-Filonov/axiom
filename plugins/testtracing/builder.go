package testtracing

import (
	"slices"
	"strings"
	"time"

	"github.com/Nikita-Filonov/axiom"
)

type treeBuilder struct {
	root  Node
	stack []openNode
}

type openNode struct {
	node  *Node
	start string
}

func buildNodes(events []axiom.Event) []Node {
	builder := treeBuilder{root: Node{Children: []Node{}}}
	for _, event := range events {
		builder.observe(event)
	}
	return builder.root.Children
}

func (b *treeBuilder) observe(event axiom.Event) {
	switch event.Type {
	case axiom.EventTypeCaseStart,
		axiom.EventTypeCaseFinish:
		// Native cleanup may emit more events after case.finish.
		b.stack = nil
	case axiom.EventTypeCasePanic:
		b.stack = nil
		b.parent().addFact(event)
	case axiom.EventTypeFixtureCleanupStart:
		// A constructor may have stopped the test with other fixtures still open.
		b.stack = nil
		b.open(event)
	case axiom.EventTypeStepStart,
		axiom.EventTypeSetupStart,
		axiom.EventTypeTeardownStart,
		axiom.EventTypeFixtureSetupStart:
		b.open(event)
	case axiom.EventTypeStepFinish,
		axiom.EventTypeSetupFinish,
		axiom.EventTypeTeardownFinish,
		axiom.EventTypeFixtureSetupFinish,
		axiom.EventTypeFixtureCleanupFinish,
		axiom.EventTypeFixtureSetupFailed,
		axiom.EventTypeFixtureCleanupPanic:
		b.close(event)
	default:
		b.parent().addFact(event)
	}
}

func (b *treeBuilder) parent() *Node {
	if len(b.stack) == 0 {
		return &b.root
	}
	return b.stack[len(b.stack)-1].node
}

func (n *Node) addFact(event axiom.Event) {
	n.Children = append(n.Children, Node{
		Kind:    event.Type.String(),
		Name:    event.Name,
		Message: event.Message,
	})
}

func (b *treeBuilder) open(event axiom.Event) {
	parent := b.parent()
	parent.Children = append(parent.Children, Node{
		Kind:       operationKind(event.Type),
		Name:       event.Name,
		Message:    event.Message,
		Incomplete: true,
	})
	node := &parent.Children[len(parent.Children)-1]
	b.stack = append(b.stack, openNode{node: node, start: event.Time})
}

func (b *treeBuilder) close(event axiom.Event) {
	kind := operationKind(event.Type)

	for i, entry := range slices.Backward(b.stack) {
		if entry.node.Kind != kind || entry.node.Name != event.Name {
			continue
		}

		// Fixture failures replace the finish event. Step panics have a separate finish.
		if event.Type == axiom.EventTypeFixtureSetupFailed || event.Type == axiom.EventTypeFixtureCleanupPanic {
			entry.node.addFact(event)
		}
		entry.node.Incomplete = false
		entry.node.Duration = elapsed(entry.start, event.Time)
		b.stack = b.stack[:i]
		return
	}

	// A failed lookup, for example, has no matching setup start.
	b.parent().addFact(event)
}

// Strip the last phase from a known operation, e.g. fixture.setup.failed → fixture.setup.
func operationKind(eventType axiom.EventType) string {
	name := eventType.String()
	return name[:strings.LastIndexByte(name, '.')]
}

func elapsed(start, end string) time.Duration {
	from, startErr := time.Parse(time.RFC3339Nano, start)
	to, endErr := time.Parse(time.RFC3339Nano, end)
	if startErr != nil || endErr != nil || to.Before(from) {
		return 0
	}
	return to.Sub(from)
}
