package axiom

import "slices"

// Severity classifies a case for reporting and filtering.
type Severity string

// Severity values classify the reported impact of a case.
const (
	SeverityBlocker  Severity = "blocker"
	SeverityCritical Severity = "critical"
	SeverityNormal   Severity = "normal"
	SeverityMinor    Severity = "minor"
	SeverityTrivial  Severity = "trivial"
)

// Link references an external resource. Reporters interpret Name and Type.
type Link struct {
	URL  string
	Name string
	Type string
}

// Meta holds descriptive test metadata. Nonempty scalar Case fields override
// Runner fields, lists append, and each Case label replaces all values for its key.
type Meta struct {
	Epic        string
	Tags        []string
	Owner       string
	Suite       string
	Story       string
	Layer       string
	Links       []Link
	Issues      []string
	Labels      map[string][]string
	Feature     string
	Platform    string
	Severity    Severity
	SubSuite    string
	TestCases   []string
	ParentSuite string
}

// MetaOption configures Meta.
type MetaOption func(*Meta)

// NewMeta returns metadata with the supplied options.
func NewMeta(options ...MetaOption) Meta {
	m := Meta{}
	for _, option := range options {
		option(&m)
	}

	return m
}

// WithMetaEpic sets the epic classification.
func WithMetaEpic(epic string) MetaOption {
	return func(m *Meta) { m.Epic = epic }
}

// WithMetaOwner sets the person or team responsible for the test.
func WithMetaOwner(owner string) MetaOption {
	return func(m *Meta) { m.Owner = owner }
}

// WithMetaSuite sets the suite name used in reports.
func WithMetaSuite(suite string) MetaOption {
	return func(m *Meta) { m.Suite = suite }
}

// WithMetaStory sets the story classification.
func WithMetaStory(story string) MetaOption {
	return func(m *Meta) { m.Story = story }
}

// WithMetaLayer sets the test layer classification.
func WithMetaLayer(layer string) MetaOption {
	return func(m *Meta) { m.Layer = layer }
}

// WithMetaFeature sets the feature classification.
func WithMetaFeature(feature string) MetaOption {
	return func(m *Meta) { m.Feature = feature }
}

// WithMetaPlatform sets the platform classification.
func WithMetaPlatform(platform string) MetaOption {
	return func(m *Meta) { m.Platform = platform }
}

// WithMetaSeverity sets the reported severity.
func WithMetaSeverity(severity Severity) MetaOption {
	return func(m *Meta) { m.Severity = severity }
}

// WithMetaSubSuite sets the nested suite name used in reports.
func WithMetaSubSuite(subSuite string) MetaOption {
	return func(m *Meta) { m.SubSuite = subSuite }
}

// WithMetaParentSuite sets the parent suite name used in reports.
func WithMetaParentSuite(parentSuite string) MetaOption {
	return func(m *Meta) { m.ParentSuite = parentSuite }
}

// WithMetaTag appends one tag.
func WithMetaTag(tag string) MetaOption {
	return func(m *Meta) { m.Tags = append(m.Tags, tag) }
}

// WithMetaTags appends tags in the supplied order.
func WithMetaTags(tags ...string) MetaOption {
	return func(m *Meta) { m.Tags = append(m.Tags, tags...) }
}

// WithMetaLink appends one external link.
func WithMetaLink(link Link) MetaOption {
	return WithMetaLinks(link)
}

// WithMetaLinks appends external links in the supplied order.
func WithMetaLinks(links ...Link) MetaOption {
	return func(m *Meta) { m.Links = append(m.Links, links...) }
}

// WithMetaIssue appends one issue reference.
func WithMetaIssue(issue string) MetaOption {
	return func(m *Meta) { m.Issues = append(m.Issues, issue) }
}

// WithMetaIssues appends issue references in the supplied order.
func WithMetaIssues(issues ...string) MetaOption {
	return func(m *Meta) { m.Issues = append(m.Issues, issues...) }
}

// WithMetaLabel replaces all values for key in the supplied order.
// Passing no values clears the inherited values for that key.
func WithMetaLabel(key string, values ...string) MetaOption {
	return WithMetaLabels(map[string][]string{key: values})
}

// WithMetaLabels copies each list of values into Meta, replacing matching keys.
func WithMetaLabels(labels map[string][]string) MetaOption {
	return func(m *Meta) { m.Labels = mergeLabels(m.Labels, labels) }
}

// WithMetaTestCase appends one external test case reference.
func WithMetaTestCase(testCase string) MetaOption {
	return func(m *Meta) { m.TestCases = append(m.TestCases, testCase) }
}

// WithMetaTestCases appends external test case references.
func WithMetaTestCases(testCases []string) MetaOption {
	return func(m *Meta) { m.TestCases = append(m.TestCases, testCases...) }
}

func mergeLabels(dst, src map[string][]string) map[string][]string {
	if dst == nil {
		dst = make(map[string][]string, len(src))
	}
	for key, values := range src {
		dst[key] = slices.Clone(values)
	}
	return dst
}

// Copy returns independent collections, including each label's values.
func (m *Meta) Copy() Meta {
	result := *m
	result.Tags = slices.Clone(m.Tags)
	result.Links = slices.Clone(m.Links)
	result.Issues = slices.Clone(m.Issues)
	result.TestCases = slices.Clone(m.TestCases)
	if m.Labels != nil {
		result.Labels = mergeLabels(nil, m.Labels)
	}

	return result
}

// Join merges other over m, appending lists and overriding nonempty scalar
// fields and matching label keys.
func (m *Meta) Join(other Meta) Meta {
	result := m.Copy()

	if other.Epic != "" {
		result.Epic = other.Epic
	}
	if other.Owner != "" {
		result.Owner = other.Owner
	}
	if other.Suite != "" {
		result.Suite = other.Suite
	}
	if other.Story != "" {
		result.Story = other.Story
	}
	if other.Layer != "" {
		result.Layer = other.Layer
	}
	if other.Feature != "" {
		result.Feature = other.Feature
	}
	if other.Platform != "" {
		result.Platform = other.Platform
	}
	if other.Severity != "" {
		result.Severity = other.Severity
	}
	if other.SubSuite != "" {
		result.SubSuite = other.SubSuite
	}
	if other.ParentSuite != "" {
		result.ParentSuite = other.ParentSuite
	}

	result.Tags = append(result.Tags, other.Tags...)
	result.Links = append(result.Links, other.Links...)
	result.Issues = append(result.Issues, other.Issues...)
	result.TestCases = append(result.TestCases, other.TestCases...)

	if len(other.Labels) > 0 {
		result.Labels = mergeLabels(result.Labels, other.Labels)
	}

	return result
}

// Normalize initializes collection fields and defaults Severity to normal.
func (m *Meta) Normalize() {
	if m.Tags == nil {
		m.Tags = []string{}
	}
	if m.Links == nil {
		m.Links = []Link{}
	}
	if m.Issues == nil {
		m.Issues = []string{}
	}
	if m.Labels == nil {
		m.Labels = map[string][]string{}
	}
	if m.Severity == "" {
		m.Severity = SeverityNormal
	}
	if m.TestCases == nil {
		m.TestCases = []string{}
	}
}
