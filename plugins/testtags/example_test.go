package testtags_test

import (
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtags"
	"github.com/stretchr/testify/assert"
)

func TestTagsExample(t *testing.T) {
	// Either included tag is enough. Exclusion always wins.
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtags.Plugin(
				testtags.WithConfigInclude("smoke"),
				testtags.WithConfigInclude("regression"),
				testtags.WithConfigExclude("slow"),
			),
		),
	)

	login := axiom.NewCase(
		axiom.WithCaseName("Login"),
		axiom.WithCaseMeta(axiom.WithMetaTag("smoke")),
	)
	export := axiom.NewCase(
		axiom.WithCaseName("Export users"),
		axiom.WithCaseMeta(axiom.WithMetaTag("regression"), axiom.WithMetaTag("slow")),
	)

	var executed []string
	for _, c := range []axiom.Case{login, export} {
		runner.RunCase(t, c, func(cfg *axiom.Config) {
			executed = append(executed, cfg.Case.Name)
		})
	}
	assert.Equal(t, []string{"Login"}, executed)
}
