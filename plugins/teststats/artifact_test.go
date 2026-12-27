package teststats

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArtifact_V2Contract(t *testing.T) {
	start := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	a := newAttemptArtifact("run-1", Attempt{
		Number:   1,
		CaseID:   "C-1",
		Name:     "login",
		TestName: "TestLogin/login",
		Meta: axiom.Meta{
			Owner: "qa",
			Tags:  []string{"smoke"},
			Links: []axiom.Link{{URL: "https://example.com/auth", Name: "Authentication API", Type: "link"}},
			Labels: map[string][]string{
				"component": {"login"},
				"jira":      {"AUTH-42", "AUTH-43"},
			},
		},
		Status:   StatusPassed,
		Start:    start,
		End:      start.Add(time.Second),
		Duration: time.Second,
	}, StateFinalized, 3)
	run := newRunArtifact(a.RunID, []attemptArtifact{a})
	// Process identity varies per binary; the rest of the format is stable.
	a.ProcessID, run.ProcessID = "process-1", "process-1"
	for name, record := range map[string]any{"attempt-v2.json": a, "run-v2.json": run} {
		t.Run(name, func(t *testing.T) {
			expected, err := os.ReadFile(filepath.Join("testdata", name))
			require.NoError(t, err)
			actual, err := json.Marshal(record)
			require.NoError(t, err)
			assert.JSONEq(t, string(expected), string(actual))
		})
	}
}

func TestArtifact_RunningAttemptDoesNotInventOutcome(t *testing.T) {
	a := newAttemptArtifact("run-1", Attempt{
		Number: 1,
		Start:  time.Now(),
	}, StateRunning, 1)
	data, err := json.Marshal(a)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	assert.NotContains(t, fields, "status")
	assert.NotContains(t, fields, "finished_at")
	assert.Nil(t, newRunArtifact(a.RunID, []attemptArtifact{a}).Summary)
	prior := completedArtifact(1, StatusFailed)
	a.Number = 2
	run := newRunArtifact(a.RunID, []attemptArtifact{prior, a})
	require.NotNil(t, run.Summary)
	assert.Equal(t, StatusFailed, run.Summary.Status)
	assert.Equal(t, prior.Duration, run.Summary.Duration)
	assert.Equal(t, StateRunning, run.Attempts[1].State)
}

func TestArtifact_MetaIsSnapshot(t *testing.T) {
	meta := axiom.Meta{
		Tags:   []string{"original"},
		Labels: map[string][]string{"key": {"original"}},
	}
	a := newAttemptArtifact("run", Attempt{Meta: meta}, StateRunning, 1)
	meta.Tags[0], meta.Labels["key"][0] = "changed", "changed"
	assert.Equal(t, []string{"original"}, a.Meta.Tags)
	assert.Equal(t, []string{"original"}, a.Meta.Labels["key"])
}

func TestArtifact_LabelsAndLinks(t *testing.T) {
	api := axiom.Link{URL: "https://example.com/api", Name: "API", Type: "spec"}
	guide := axiom.Link{URL: "https://example.com/guide"}
	meta := axiom.NewMeta(
		axiom.WithMetaLabel("team", "qa"),
		axiom.WithMetaLabel("jira", "A-2", "A-1", "A-2"),
		axiom.WithMetaLabel("cleared"),
		axiom.WithMetaLinks(api, guide),
	)
	record := finalizedArtifact(1, StatusPassed)
	record.Meta = newArtifactMeta(meta)
	meta.Links[0].URL = "changed"
	meta.Labels["jira"][0] = "changed"

	fields := artifactFields(t, record)
	assert.JSONEq(t, `{
		"labels": {"team": ["qa"], "jira": ["A-2", "A-1", "A-2"], "cleared": []},
		"links": [
			{"url": "https://example.com/api", "name": "API", "type": "spec"},
			{"url": "https://example.com/guide"}
		]
	}`, string(fields["meta"]))

	data, err := json.Marshal(record)
	require.NoError(t, err)
	decoded, err := decodeAttemptArtifact(data)
	require.NoError(t, err)
	loaded := decoded.Meta.toMeta()
	assert.Equal(t, map[string][]string{
		"team":    {"qa"},
		"jira":    {"A-2", "A-1", "A-2"},
		"cleared": {},
	}, loaded.Labels)
	assert.Equal(t, []axiom.Link{api, guide}, loaded.Links)
}

func TestArtifact_DecodedMetaIsIndependent(t *testing.T) {
	record := finalizedArtifact(1, StatusPassed)
	record.Meta = artifactMeta{
		Tags:      []string{"smoke"},
		Links:     []artifactLink{{URL: "https://example.com/api"}},
		Issues:    []string{"AUTH-42"},
		Labels:    map[string][]string{"team": {"qa"}, "env": {"dev", "prod"}},
		TestCases: []string{"C-1"},
	}

	data, err := json.Marshal(record)
	require.NoError(t, err)
	decoded, err := decodeAttemptArtifact(data)
	require.NoError(t, err)

	loaded := decoded.Meta.toMeta()
	loaded.Tags[0] = "changed"
	loaded.Links[0].URL = "changed"
	loaded.Issues[0] = "changed"
	loaded.Labels["env"][0] = "changed"
	delete(loaded.Labels, "team")
	loaded.TestCases[0] = "changed"

	assert.Equal(t, record.Meta, decoded.Meta)
}

func TestArtifact_RunSummaryUsesLastCompletedAttempt(t *testing.T) {
	meta := axiom.Meta{
		Epic:        "authentication",
		Tags:        []string{"smoke"},
		Owner:       "qa",
		Suite:       "backend",
		Story:       "login",
		Layer:       "api",
		Issues:      []string{"ISSUE-1"},
		Labels:      map[string][]string{"component": {"login"}},
		Feature:     "sessions",
		Platform:    "web",
		Severity:    axiom.SeverityCritical,
		SubSuite:    "positive",
		TestCases:   []string{"C-1"},
		ParentSuite: "integration",
	}
	first := completedArtifact(1, StatusFailed)
	second := completedArtifact(2, StatusPassed)
	second.Meta = newArtifactMeta(meta)
	running := newAttemptArtifact("run-1", Attempt{
		Number: 3,
		Start:  time.Now(),
	}, StateRunning, 1)

	run := newRunArtifact("run-1", []attemptArtifact{first, second, running})

	require.NotNil(t, run.Summary)
	assert.Equal(t, StatusFlaky, run.Summary.Status)
	assert.Equal(t, meta, run.Summary.Meta.toMeta())
	assert.Equal(t, first.Duration+second.Duration, run.Summary.Duration)
}
