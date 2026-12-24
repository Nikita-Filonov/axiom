package testtimeout_test

import (
	"testing"
	"time"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testtimeout"
	"github.com/stretchr/testify/assert"
)

func TestTimeoutExample(t *testing.T) {
	runner := axiom.NewRunner(
		axiom.WithRunnerPlugins(
			testtimeout.Plugin(
				testtimeout.WithTimeout(5*time.Second),
				testtimeout.WithContextDeadline(),
			),
		),
	)

	c := axiom.NewCase(axiom.WithCaseName("Read profile"))
	runner.RunCase(t, c, func(cfg *axiom.Config) {
		// Pass this context to the RPC client so it can stop on timeout.
		ctx := cfg.Context.RPC
		_, ok := ctx.Deadline()
		assert.True(cfg.T(), ok)
		assert.NoError(cfg.T(), ctx.Err())
	})
}
