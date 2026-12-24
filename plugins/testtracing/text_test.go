package testtracing

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTree_WriteText(t *testing.T) {
	tree := Tree{
		CaseID:   "AUTH-1",
		Name:     "User registration",
		Attempt:  2,
		Status:   axiom.AttemptFailed,
		Duration: 21 * time.Millisecond,
		Children: []Node{
			{Kind: "step", Name: "Create user", Duration: 20 * time.Millisecond, Children: []Node{
				{Kind: "log", Name: "info", Message: "before\nafter"},
				{Kind: "step", Name: "Send", Duration: 1500 * time.Nanosecond, Children: []Node{
					{Kind: "step.panic", Message: "offline"},
				}},
			}},
			{Kind: "teardown", Name: "Delete", Incomplete: true},
		},
	}

	var buf bytes.Buffer
	require.NoError(t, tree.writeText(&buf))
	assert.Equal(t, `FAILED  AUTH-1  User registration  ·  attempt #2  ·  21ms
├── step Create user  (20ms)
│   ├── log info — before\nafter
│   └── step Send  (2µs)
│       └── step.panic — offline
└── teardown Delete  (incomplete)
`, buf.String())
}

func TestTree_WriteTextPending(t *testing.T) {
	tree := Tree{Name: "running", Attempt: 1, Children: []Node{{Kind: "step", Duration: time.Nanosecond}}}
	var buf bytes.Buffer
	require.NoError(t, tree.writeText(&buf))
	assert.Equal(t, "PENDING  running  ·  attempt #1\n└── step  (1ns)\n", buf.String())
}

func TestTrace_WriteText(t *testing.T) {
	trace := NewTrace()
	var buf bytes.Buffer
	require.NoError(t, trace.WriteText(&buf))
	assert.Empty(t, buf.String())
	assert.ErrorContains(t, trace.WriteText(nil), "testtracing: nil writer")

	cfg := &axiom.Config{Case: &axiom.Case{Name: "login"}, Attempt: axiom.Attempt{Number: 1}}
	Plugin(WithTrace(trace))(cfg)
	cfg.Log(axiom.NewInfoLog("started"))
	require.NoError(t, trace.WriteText(&buf))
	assert.Equal(t, "PENDING  login  ·  attempt #1\n└── log info — started\n", buf.String())

	reader, writer := io.Pipe()
	require.NoError(t, reader.Close())
	assert.ErrorIs(t, trace.WriteText(writer), io.ErrClosedPipe)
	require.NoError(t, writer.Close())
}
