package testassert_test

import (
	"strconv"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testassert"
)

func TestAssertExample(t *testing.T) {
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(testassert.Plugin()),
	)

	c := axiom.NewCase(axiom.WithCaseName("Parse page size"))
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		size, err := strconv.Atoi("25")
		cfg.Assert(axiom.NewNoErrorAssert(err, "page size must be an integer"))
		cfg.Assert(axiom.NewEqualAssert(25, size, "page size must match the request"))
	})
}
