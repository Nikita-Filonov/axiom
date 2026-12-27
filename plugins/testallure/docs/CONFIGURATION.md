# 📘 Allure Configuration

Choose where to write results, set shared Allure options and control how case metadata appears in the report.

[Plugin overview](../README.md)

---

## 📑 Table of Contents

- [Output directory](#output-directory)
- [Plugin options](#plugin-options)
- [Case metadata](#case-metadata)
- [Attachments](#attachments)

---

## Output directory

The default writer saves result files and attachments in `./allure-results` relative to the test
binary's working directory. For several packages, use an absolute path so they write to the same directory.

```sh
ALLURE_RESULTS_DIR="$PWD/allure-results" go test -count=1 ./...
```

`-count=1` runs the tests again so they produce fresh files. Use a separate directory for each run
if you want to keep earlier results.

---

## Plugin options

`testallure.Plugin(options ...ConfigOption)` applies plugin settings once at construction.
Pass native options through `testallure.WithAllureOptions`. Import
`github.com/allure-framework/allure-go/commons/gotest` as `allure`.

This runner adds a label to every result and supplies shared Axiom metadata.

```go
runner := axiom.NewRunner(
	axiom.WithRunnerPlugins(
		testallure.Plugin(
			testallure.WithAllureOptions(
				allure.WithLabel("service", "auth-service"),
			),
		),
	),
	axiom.WithRunnerMeta(
		axiom.WithMetaEpic("authentication"),
		axiom.WithMetaOwner("auth-team"),
	),
)
```

At the start of each attempt, the case and its merged metadata supply the default Allure fields.
Repeated `WithAllureOptions` calls append native options in order, after the defaults.
A nil plugin option or native option panics at construction.

- `allure.WithLabel` and `allure.WithTag` append entries. Repeated names can produce multiple labels.
- `allure.WithDisplayName` and `allure.WithDescription` replace the corresponding case text.
- `allure.WithWriter` supplies a custom writer in place of the default filesystem writer.

### A smaller report

For a single login case, register the following plugin with `axiom.WithCasePlugins` instead of
installing the runner plugin above.

```go
plugin := testallure.Plugin(
	testallure.WithAllureOptions(allure.WithDisplayName("Login")),
	testallure.WithoutSetupSteps(),
	testallure.WithoutTeardownSteps(),
	testallure.WithoutAttachments(),
	testallure.WithoutMetadata(),
)
```

**Expected result**

Allure shows `Login`, the regular steps and the test outcome. Setup and teardown still run.
The report omits Axiom artefacts and the automatic mapping of case ID, name, description and
merged metadata. Without an explicit display name, Allure uses the Go test name.

---

## Case metadata

Use this case with the runner above and the [login test body](../README.md#example).

```go
c := axiom.NewCase(
	axiom.WithCaseID("AUTH-001"),
	axiom.WithCaseName("user can log in"),
	axiom.WithCaseDescription("Sign in with valid credentials."),
	axiom.WithCaseMeta(
		axiom.WithMetaFeature("login"),
		axiom.WithMetaStory("valid credentials"),
		axiom.WithMetaSeverity(axiom.SeverityCritical),
		axiom.WithMetaTag("smoke"),
		axiom.WithMetaLabel("component", "login", "sessions"),
		axiom.WithMetaLink(axiom.Link{
			URL:  "https://example.com/auth",
			Name: "Authentication API",
			Type: "link",
		}),
		axiom.WithMetaIssue("https://issues.example.com/AUTH-42"),
		axiom.WithMetaTestCase("https://tms.example.com/cases/101"),
	),
)
```

**Expected result**

The case inherits the `authentication` epic and `auth-team` owner. Allure also receives the
`service` label from the plugin, two `component` labels and a link to the authentication API.

| Axiom field                                                  | Allure result                      |
|--------------------------------------------------------------|------------------------------------|
| `Case.ID`                                                    | `ALLURE_ID` label and `testCaseId` |
| `Case.Name`, `Case.Description`                              | Display name and description       |
| `Meta.Epic`, `Meta.Feature`, `Meta.Story`                    | Behavior hierarchy                 |
| `Meta.ParentSuite`, `Meta.Suite`, `Meta.SubSuite`            | Suite hierarchy                    |
| `Meta.Owner`, `Meta.Severity`, `Meta.Layer`, `Meta.Platform` | Corresponding labels               |
| `Meta.Tags`                                                  | One `tag` label per entry          |
| `Meta.Labels`                                                | One label per value, sorted by key |
| `Meta.Issues`, `Meta.TestCases`                              | Links of type `issue` and `tms`    |
| `Meta.Links`                                                 | Links with custom names and types  |

Values for the same key keep their order. To report multiple Jira labels, use
`axiom.WithMetaLabel("jira", "AUTH-42", "AUTH-43")`. For a clickable reference, use
`axiom.WithMetaLink`. Allure receives custom links after issue and TMS links, skipping empty URLs.

See [metadata merging](../../../docs/meta#merge-semantics) for runner and case precedence.
For a custom integration, [`testallure.BuildAllureOptions(cfg)`](../builder.go) returns
the same mapping as native Allure options.

### Issue and TMS links

The plugin skips empty entries and uses each remaining string as both the link name and URL.
`allure-go` leaves identifiers such as `AUTH-42` unchanged. Supply the full URL for a clickable link.

---

## Attachments

Call `cfg.Artefact` inside a step to attach data to that step. Outside a step, the attachment
belongs to the test. The [login example](../README.md#example) shows the JSON case.

`WithoutAttachments()` omits Axiom artefacts from Allure. Other artefact sinks still receive the data.
The assertion adapter controls its own [stack attachments](ASSERTIONS.md#stack-traces).

| Axiom constructor  | Allure content type        |
|--------------------|----------------------------|
| `NewJSONArtefact`  | `application/json`         |
| `NewTextArtefact`  | `text/plain`               |
| `NewBytesArtefact` | `application/octet-stream` |

Pass the Go value directly to `NewJSONArtefact`. It encodes the value itself. Passing pre-encoded
`[]byte` would produce a base64 string in the JSON file.

The plugin ignores unsupported [artefact types](../../../docs/artefact). If a supported artefact
arrives without an active Allure context, the plugin logs a warning and drops the attachment.
