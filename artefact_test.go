package axiom_test

import (
	"encoding/json"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewArtefact_WithOptions(t *testing.T) {
	data := []byte("payload")

	a := axiom.NewArtefact(
		axiom.WithArtefactName("test"),
		axiom.WithArtefactType(axiom.ArtefactTypeText),
		axiom.WithArtefactData(data),
	)

	assert.Equal(t, "test", a.Name)
	assert.Equal(t, axiom.ArtefactTypeText, a.Type)
	assert.Equal(t, data, a.Data)
}

func TestArtefactTypeString(t *testing.T) {
	assert.Equal(t, "text", axiom.ArtefactTypeText.String())
}

func TestNewArtefact_LastOptionWins(t *testing.T) {
	a := axiom.NewArtefact(
		axiom.WithArtefactType(axiom.ArtefactTypeText),
		axiom.WithArtefactData([]byte("first")),
		axiom.WithArtefactType(axiom.ArtefactTypeJSON),
		axiom.WithArtefactData([]byte("{}")),
	)

	assert.Equal(t, axiom.ArtefactTypeJSON, a.Type)
	assert.Equal(t, []byte("{}"), a.Data)
}

func TestNewArtefact_NilOptionPanics(t *testing.T) {
	assert.Panics(t, func() { axiom.NewArtefact(nil) })
	assert.Panics(t, func() { axiom.NewTextArtefact("note", "text", nil) })
}

func TestNewTextArtefact_PreservesCallerOptions(t *testing.T) {
	source := axiom.NewArtefactKey[string]("example.source")
	options := []axiom.ArtefactOption{
		axiom.WithArtefactName("fallback"),
		axiom.WithArtefactType(axiom.ArtefactTypeJSON),
		axiom.WithArtefactData([]byte("{}")),
		source.Value("client"),
	}
	before := axiom.NewArtefact(options...)

	// The constructor must leave the unused tail of the slice intact.
	attachment := axiom.NewTextArtefact("", "", options[:1]...)
	assert.Empty(t, attachment.Name)
	assert.Equal(t, before, axiom.NewArtefact(options...))
}

func TestArtefactConstructors_EmptyPayloads(t *testing.T) {
	fallback := axiom.WithArtefactData([]byte("fallback"))
	assert.Nil(t, axiom.NewBytesArtefact("nil", nil, fallback).Data)
	assert.Equal(t, []byte{}, axiom.NewBytesArtefact("empty", []byte{}, fallback).Data)
	assert.Equal(t, []byte{}, axiom.NewTextArtefact("empty", "", fallback).Data)

	payload, err := axiom.NewJSONArtefact("nil", nil, fallback)
	require.NoError(t, err)
	assert.Equal(t, []byte("null"), payload.Data)
}

func TestArtefactConstructors_RequiredFieldsTakePrecedence(t *testing.T) {
	source := axiom.NewArtefactKey[string]("example.source")
	options := []axiom.ArtefactOption{
		axiom.WithArtefactName("other"),
		axiom.WithArtefactType("custom"),
		axiom.WithArtefactData([]byte("other")),
		source.Value("client"),
		source.Value("server"),
	}

	payload, err := axiom.NewJSONArtefact("response", map[string]int{"id": 1}, options...)
	require.NoError(t, err)
	raw := []byte{1, 2, 3}
	attachment := axiom.NewBytesArtefact("response", raw, options...)
	raw[0] = 4

	for _, tc := range []struct {
		kind  axiom.ArtefactType
		input axiom.Artefact
		data  []byte
	}{
		{axiom.ArtefactTypeText, axiom.NewTextArtefact("response", "ok", options...), []byte("ok")},
		{axiom.ArtefactTypeBytes, attachment, []byte{4, 2, 3}},
		{axiom.ArtefactTypeJSON, payload, []byte("{\n  \"id\": 1\n}")},
	} {
		t.Run(tc.kind.String(), func(t *testing.T) {
			assert.Equal(t, tc.kind, tc.input.Type)
			assert.Equal(t, "response", tc.input.Name)
			assert.Equal(t, tc.data, tc.input.Data)
			assert.Equal(t, "server", source.Get(tc.input))
		})
	}
}

func TestNewTextArtefact(t *testing.T) {
	a := axiom.NewTextArtefact("log", "hello world")

	assert.Equal(t, "log", a.Name)
	assert.Equal(t, axiom.ArtefactTypeText, a.Type)
	assert.Equal(t, []byte("hello world"), a.Data)
}

func TestNewBytesArtefact(t *testing.T) {
	raw := []byte{1, 2, 3}

	a := axiom.NewBytesArtefact("bin", raw)

	assert.Equal(t, "bin", a.Name)
	assert.Equal(t, axiom.ArtefactTypeBytes, a.Type)
	assert.Equal(t, raw, a.Data)
}

func TestNewJSONArtefact_OK(t *testing.T) {
	input := map[string]any{
		"id":   1,
		"name": "test",
	}

	a, err := axiom.NewJSONArtefact("json", input)
	require.NoError(t, err)

	assert.Equal(t, "json", a.Name)
	assert.Equal(t, axiom.ArtefactTypeJSON, a.Type)
	assert.NotEmpty(t, a.Data)

	var decoded map[string]any
	err = json.Unmarshal(a.Data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, float64(1), decoded["id"]) // json.Unmarshal -> float64
	assert.Equal(t, "test", decoded["name"])
}

func TestNewJSONArtefact_EncodesBeforeApplyingOptions(t *testing.T) {
	payload := map[string]int{"status": 200}
	attachment, err := axiom.NewJSONArtefact("response", payload, func(*axiom.Artefact) {
		payload["status"] = 500
	})

	require.NoError(t, err)
	assert.Equal(t, 500, payload["status"])
	assert.JSONEq(t, `{"status":200}`, string(attachment.Data))
}

func TestNewJSONArtefact_Error(t *testing.T) {
	input := func() {}

	a, err := axiom.NewJSONArtefact("broken", input, func(*axiom.Artefact) {
		t.Error("options must not run after a marshal error")
	})

	require.Error(t, err)
	assert.Equal(t, axiom.Artefact{}, a)
}

func TestNewArtefact_Empty(t *testing.T) {
	a := axiom.NewArtefact()

	assert.Empty(t, a.Name)
	assert.Empty(t, a.Type)
	assert.Nil(t, a.Data)
}

func TestNewJSONArtefact_Indented(t *testing.T) {
	a, err := axiom.NewJSONArtefact("x", map[string]int{"a": 1})
	require.NoError(t, err)

	assert.Contains(t, string(a.Data), "\n")
	assert.Contains(t, string(a.Data), "  ")
}
