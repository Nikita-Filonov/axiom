package axiom_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogValue_NilOverridePreservesOriginal(t *testing.T) {
	key := axiom.NewLogKey[any]("example.response")
	original := axiom.NewLog(key.Value("created"))
	updated := original
	clearValue := key.Value(nil)
	clearValue(&updated)

	value, ok := key.TryGet(updated)
	assert.True(t, ok)
	assert.Nil(t, value)
	assert.Equal(t, "created", key.Get(original))
}

func TestLogValue_StaysOutOfJSON(t *testing.T) {
	callback := axiom.NewLogKey[func()]("example.callback")
	entry := axiom.NewInfoLog("ready", callback.Value(func() {}))

	data, err := json.Marshal(entry)
	require.NoError(t, err)
	assert.JSONEq(t, `{"Text":"ready","Level":"info"}`, string(data))
	assert.NotNil(t, callback.Get(entry))
}

func TestLogValue_OptionsPreserveEarlierSnapshots(t *testing.T) {
	code := axiom.NewLogKey[int]("http.status_code")
	var snapshot axiom.Log

	entry := axiom.NewInfoLog(
		"response",
		code.Value(200),
		func(l *axiom.Log) { snapshot = *l },
		code.Value(201),
	)

	assert.Equal(t, 200, code.Get(snapshot))
	assert.Empty(t, snapshot.Level)
	assert.Empty(t, snapshot.Text)
	assert.Equal(t, 201, code.Get(entry))
	assert.Equal(t, axiom.LogLevelInfo, entry.Level)
	assert.Equal(t, "response", entry.Text)
}

func TestLogValue_ConcurrentCopiesAndOptionReuse(t *testing.T) {
	id := axiom.NewLogKey[int]("example.id")
	source := axiom.NewLogKey[string]("example.source")
	shared := source.Value("client")
	original := axiom.NewInfoLog("request", shared)

	var workers sync.WaitGroup
	for i := range 16 {
		workers.Go(func() {
			setID := id.Value(i)
			copied := original
			setID(&copied)
			fresh := axiom.NewInfoLog("request", shared, setID)

			for _, entry := range []axiom.Log{copied, fresh} {
				assert.Equal(t, i, id.Get(entry))
				assert.Equal(t, "client", source.Get(entry))
			}
		})
	}
	workers.Wait()

	_, ok := id.TryGet(original)
	assert.False(t, ok)
}
