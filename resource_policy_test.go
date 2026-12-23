package axiom_test

import (
	"cmp"
	"testing"

	"github.com/Nikita-Filonov/axiom"
	"github.com/stretchr/testify/assert"
)

func TestResourcePolicy_InvalidSettings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		option  axiom.ResourcePolicyOption
		message string
	}{
		{
			name:    "join",
			option:  func(p *axiom.ResourcePolicy) { p.Join.Mode = "unknown" },
			message: `axiom: invalid join mode "unknown"`,
		},
		{
			name:    "cleanup",
			option:  func(p *axiom.ResourcePolicy) { p.Cleanup.Panic = "unknown" },
			message: `axiom: invalid cleanup panic mode "unknown"`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.PanicsWithValue(t, tc.message, func() { axiom.NewResourcePolicy(tc.option) })

			var resources axiom.Resources
			tc.option(&resources.Policy)
			assert.PanicsWithValue(t, tc.message, resources.Normalize)
		})
	}
}

func TestResourcePolicy_RepeatedOptions(t *testing.T) {
	runner := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
			axiom.WithResourceJoin(),
			axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
			axiom.WithResourceCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
		),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderLIFO)),
		),
	)

	policy := runner.Resources.Policy
	assert.Equal(t, axiom.JoinModeBorrow, policy.Join.Mode)
	assert.Equal(t, axiom.CleanupOrderLIFO, policy.Cleanup.Order)
	assert.Equal(t, axiom.CleanupPanicContinue, policy.Cleanup.Panic)
}

func TestResourcePolicy_Merge(t *testing.T) {
	base := axiom.NewResourcePolicy(
		axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeFresh)),
		axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
	)
	overlay := axiom.NewResourcePolicy(
		axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeInherit)),
		axiom.WithResourceCleanup(axiom.WithCleanupPanic(axiom.CleanupPanicContinue)),
	)

	merged := base.Merge(overlay)

	assert.Equal(t, axiom.JoinModeInherit, merged.Join.Mode)
	assert.Equal(t, axiom.CleanupOrderFIFO, merged.Cleanup.Order)
	assert.Equal(t, axiom.CleanupPanicContinue, merged.Cleanup.Panic)
}

func TestResourcePolicy_JoinModeFresh(t *testing.T) {
	type client struct{ closed bool }

	build := func(*axiom.Runner) (*client, func(), error) {
		c := &client{}
		return c, func() { c.closed = true }, nil
	}

	api := axiom.DefineResource("api", build)
	db := axiom.DefineResource("db", build)

	base := axiom.NewRunner(axiom.WithRunnerResources(api))
	overlay := axiom.NewRunner(
		axiom.WithRunnerResources(db),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeFresh)),
		),
	)

	baseAPI := api.Get(base)
	overlayDB := db.Get(overlay)

	joined := base.Join(overlay)
	assert.Empty(t, joined.Resources.Cache())

	joinedAPI := api.Get(joined)
	joinedDB := db.Get(joined)

	assert.NotSame(t, baseAPI, joinedAPI)
	assert.NotSame(t, overlayDB, joinedDB)
	assert.Same(t, joinedAPI, api.Get(joined))

	joined.ApplyFinish()
	assert.True(t, joinedAPI.closed)
	assert.True(t, joinedDB.closed)
	assert.False(t, baseAPI.closed)
	assert.False(t, overlayDB.closed)

	base.ApplyFinish()
	overlay.ApplyFinish()
	assert.True(t, baseAPI.closed)
	assert.True(t, overlayDB.closed)
}

func TestResourcePolicy_JoinModeBorrow(t *testing.T) {
	var cleaned []string

	resource := func(name string) axiom.ResourceDef[*string] {
		return axiom.DefineResource(name, func(*axiom.Runner) (*string, func(), error) {
			value := name
			return &value, func() { cleaned = append(cleaned, name) }, nil
		})
	}

	db := resource("db")
	api := resource("api")
	worker := resource("worker")

	base := axiom.NewRunner(
		axiom.WithRunnerResources(db, worker),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
		),
	)
	overlay := axiom.NewRunner(axiom.WithRunnerResources(api))

	baseDB := db.Get(base)
	overlayAPI := api.Get(overlay)

	joined := base.Join(overlay)
	assert.Same(t, baseDB, db.Get(joined))
	assert.Same(t, overlayAPI, api.Get(joined))

	worker.Get(joined)
	joined.ApplyFinish()
	assert.Equal(t, []string{"worker"}, cleaned)
	assert.NotContains(t, base.Resources.Cache(), "worker")

	overlay.ApplyFinish()
	base.ApplyFinish()
	assert.Equal(t, []string{"worker", "api", "db"}, cleaned)
}

func TestResourcePolicy_JoinModeExplicitInheritOverridesFresh(t *testing.T) {
	var cleanups int

	db := axiom.DefineResource("db", func(*axiom.Runner) (*int, func(), error) {
		return new(int), func() { cleanups++ }, nil
	})

	base := axiom.NewRunner(
		axiom.WithRunnerResources(db),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeFresh)),
		),
	)
	overlay := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeInherit)),
		),
	)

	original := db.Get(base)

	joined := base.Join(overlay)
	assert.Same(t, original, db.Get(joined))
	assert.Equal(t, axiom.JoinModeFresh, joined.Parent.Resources.Policy.Join.Mode)
	assert.Same(t, original, db.Get(joined.Parent))

	joined.ApplyFinish()
	assert.Equal(t, 1, cleanups)

	base.ApplyFinish()
	assert.Equal(t, 2, cleanups)
}

func TestResourcePolicy_JoinWithSameName(t *testing.T) {
	for _, tc := range []struct {
		mode    axiom.JoinMode
		builds  int
		cleaned []string
	}{
		{"", 2, []string{"overlay", "base"}},
		{axiom.JoinModeInherit, 2, []string{"overlay", "base"}},
		{axiom.JoinModeBorrow, 2, nil},
		{axiom.JoinModeFresh, 3, []string{"overlay"}},
	} {
		t.Run(cmp.Or(string(tc.mode), "default"), func(t *testing.T) {
			var builds int
			var ranked int
			var cleaned []string

			db := func(owner string) axiom.ResourceDef[string] {
				return axiom.DefineResource("db", func(*axiom.Runner) (string, func(), error) {
					builds++
					return owner, func() { cleaned = append(cleaned, owner) }, nil
				})
			}
			priority := func(name string) int {
				assert.Equal(t, "db", name)
				ranked++
				return 0
			}

			base := axiom.NewRunner(axiom.WithRunnerResources(db("base")))
			overlay := axiom.NewRunner(
				axiom.WithRunnerResources(db("overlay")),
				axiom.WithRunnerResourcePolicy(
					axiom.WithResourceJoin(axiom.WithJoinMode(tc.mode)),
					axiom.WithResourceCleanup(axiom.WithCleanupPriority(priority)),
				),
			)

			key := axiom.NewResourceKey[string]("db")
			assert.Equal(t, "base", key.Get(base))
			assert.Equal(t, "overlay", key.Get(overlay))

			joined := base.Join(overlay)
			assert.Equal(t, "overlay", key.Get(joined))
			assert.Equal(t, tc.builds, builds)

			joined.ApplyFinish()
			assert.Equal(t, tc.cleaned, cleaned)
			assert.Equal(t, len(tc.cleaned), ranked)

			cleaned = nil
			overlay.ApplyFinish()
			base.ApplyFinish()
			assert.Equal(t, []string{"overlay", "base"}, cleaned)
		})
	}
}

func TestResourcePolicy_JoinKeepsCleanupOrderIndependent(t *testing.T) {
	var cleaned []string

	db := resourceWithCleanup("db", func() { cleaned = append(cleaned, "db") })
	api := resourceWithCleanup("api", func() { cleaned = append(cleaned, "api") })

	base := axiom.NewRunner(
		axiom.WithRunnerResources(db, api),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderFIFO)),
		),
	)
	overlay := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceCleanup(axiom.WithCleanupOrder(axiom.CleanupOrderLIFO)),
		),
	)

	axiom.UseResources("db", "api")(base)
	joined := base.Join(overlay)

	joined.ApplyFinish()
	assert.Equal(t, []string{"api", "db"}, cleaned)

	cleaned = nil
	base.ApplyFinish()
	assert.Equal(t, []string{"db", "api"}, cleaned)
}

func TestResourcePolicy_CopyIgnoresJoinMode(t *testing.T) {
	for _, mode := range []axiom.JoinMode{axiom.JoinModeFresh, axiom.JoinModeBorrow} {
		t.Run(string(mode), func(t *testing.T) {
			var cleanups int

			db := axiom.DefineResource("db", func(*axiom.Runner) (*int, func(), error) {
				return new(int), func() { cleanups++ }, nil
			})
			runner := axiom.NewRunner(
				axiom.WithRunnerResources(db),
				axiom.WithRunnerResourcePolicy(axiom.WithResourceJoin(axiom.WithJoinMode(mode))),
			)

			original := db.Get(runner)
			clone := runner.Copy()
			assert.Same(t, original, db.Get(clone))
			assert.Equal(t, mode, clone.Resources.Policy.Join.Mode)

			clone.ApplyFinish()
			assert.Equal(t, 1, cleanups)

			runner.ApplyFinish()
			assert.Equal(t, 2, cleanups)
		})
	}
}

func TestResourcePolicy_InheritAfterBorrow(t *testing.T) {
	var cleaned []string

	db := resourceWithCleanup("db", func() { cleaned = append(cleaned, "db") })
	api := resourceWithCleanup("api", func() { cleaned = append(cleaned, "api") })

	owner := axiom.NewRunner(axiom.WithRunnerResources(db))
	borrow := axiom.NewRunner(
		axiom.WithRunnerResources(api),
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeBorrow)),
		),
	)
	inherit := axiom.NewRunner(
		axiom.WithRunnerResourcePolicy(
			axiom.WithResourceJoin(axiom.WithJoinMode(axiom.JoinModeInherit)),
		),
	)

	db.Get(owner)
	borrower := owner.Join(borrow)
	api.Get(borrower)

	joined := borrower.Join(inherit)
	axiom.UseResources("db", "api")(joined)
	joined.ApplyFinish()
	assert.Equal(t, []string{"api"}, cleaned)

	borrower.ApplyFinish()
	owner.ApplyFinish()
	assert.Equal(t, []string{"api", "api", "db"}, cleaned)
}
