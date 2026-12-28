package axiom_test

import (
	"fmt"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestLogKey_UsesNameAndType(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status")
	same := axiom.NewLogKey[int]("http.status")
	text := axiom.NewLogKey[string]("http.status")

	entry := axiom.NewLog(
		code.Value(200),
		axiom.WithLogValue(same, 201),
		text.Value("Created"),
	)

	assert.Equal(t, "http.status", code.Name())
	assert.Equal(t, 201, code.Get(entry))
	assert.Equal(t, 201, axiom.MustLogValue(entry, same))
	assert.Equal(t, "Created", text.Get(entry))
}

func TestLogKey_MissingValue(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status")
	size := axiom.NewLogKey[int]("http.size")
	text := axiom.NewLogKey[string]("http.status")
	entry := axiom.NewLog(size.Value(42), text.Value("Created"))

	for _, log := range []axiom.Log{{}, entry} {
		value, ok := code.TryGet(log)
		assert.False(t, ok)
		assert.Zero(t, value)
		assert.PanicsWithValue(t, `log: missing value for key "http.status"`, func() {
			code.Get(log)
		})
	}
}

func TestLogKey_InvalidKey(t *testing.T) {
	assert.PanicsWithValue(t, "log: key name must not be empty", func() {
		axiom.NewLogKey[int]("")
	})

	var key axiom.LogKey[int]
	const message = "log: key must be created with NewLogKey"
	assert.PanicsWithValue(t, message, func() { key.Value(201) })
	assert.PanicsWithValue(t, message, func() { key.TryGet(axiom.Log{}) })
	assert.PanicsWithValue(t, message, func() { key.Get(axiom.Log{}) })
}

func ExampleLogKey() {
	statusCode := axiom.NewLogKey[int]("http.status_code")
	cfg := &axiom.Config{}
	cfg.Runtime.EmitLogSink(func(entry axiom.Log) {
		if code, ok := statusCode.TryGet(entry); ok {
			fmt.Println(entry.Text, code)
		}
	})

	cfg.Log(axiom.NewInfoLog("POST /users", statusCode.Value(201)))
	// Output: POST /users 201
}
