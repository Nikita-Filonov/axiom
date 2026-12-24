package testexplain

import "github.com/Nikita-Filonov/axiom"

// ExplainRunner snapshots a runner's current configuration. It panics for nil r.
func ExplainRunner(r *axiom.Runner) Explanation {
	if r == nil {
		panic("explain: nil *axiom.Runner")
	}
	return explainRunner(r, map[*axiom.Runner]bool{})
}

func explainRunner(r *axiom.Runner, path map[*axiom.Runner]bool) Explanation {
	if path[r] {
		return Explanation{Kind: ExplanationKindRunner, Runner: &RunnerExplanation{Cycle: true}}
	}

	meta := r.Meta.Copy()
	meta.Normalize()

	retry := r.Retry.Copy()
	retry.Normalize()

	context := r.Context.Copy()
	context.Normalize()

	// Parallel attempts can change the resource cache and cleanups. Read only definitions.
	shape := &RunnerExplanation{
		Fixtures:  sortedMapKeys(r.Fixtures.Registry),
		Resources: sortedMapKeys(r.Resources.Registry),
		Plugins:   explainCallables(r.Plugins),
		Meta:      meta.Copy(),
		Skip:      explainSkip(r.Skip),
		Retry:     explainRetry(retry),
		Parallel:  explainParallel(r.Parallel),
		Context:   explainContext(context),
		Hooks:     explainHooks(r.Hooks),
		Runtime:   explainRuntime(r.Runtime),
	}
	explainRunnerSources(r, shape, path)

	return Explanation{
		Kind:      ExplanationKindRunner,
		Runner:    shape,
		Meta:      meta,
		Skip:      shape.Skip,
		Retry:     shape.Retry,
		Parallel:  shape.Parallel,
		Context:   shape.Context,
		Fixtures:  copyStrings(shape.Fixtures),
		Resources: copyStrings(shape.Resources),
		Hooks:     shape.Hooks,
		Plugins: PluginsExplanation{
			Runner: shape.Plugins,
			Total:  shape.Plugins.Count,
		},
		Runtime: shape.Runtime,
	}
}

func explainRunnerSources(r *axiom.Runner, shape *RunnerExplanation, path map[*axiom.Runner]bool) {
	path[r] = true
	defer delete(path, r)
	if r.Parent != nil {
		parent := explainRunner(r.Parent, path)
		shape.Parent = &parent
	}
	if r.Overlay != nil {
		overlay := explainRunner(r.Overlay, path)
		shape.Overlay = &overlay
	}
}

// ExplainConfig snapshots an attempt's merged configuration. It panics for nil c.
func ExplainConfig(c *axiom.Config) Explanation {
	if c == nil {
		panic("explain: nil *axiom.Config")
	}

	meta := c.Meta.Copy()
	meta.Normalize()

	retry := c.Retry.Copy()
	retry.Normalize()

	context := c.Context.Copy()
	context.Normalize()

	source := Explanation{Runner: &RunnerExplanation{}, Resources: []string{}}
	if c.Runner != nil {
		source = ExplainRunner(c.Runner)
	}

	plugins := source.Plugins
	var caseExplanation *CaseExplanation
	if c.Case != nil {
		plugins.Case = explainCallables(c.Case.Plugins)
		plugins.Total += plugins.Case.Count

		caseExplanation = &CaseExplanation{
			ID:          c.Case.ID,
			Name:        c.Case.Name,
			Description: c.Case.Description,
			ParamsType:  paramsType(c.Case.Params),
			Fixtures:    sortedMapKeys(c.Case.Fixtures.Registry),
			Plugins:     plugins.Case,
			Meta:        c.Case.Meta.Copy(),
			Skip:        explainSkip(c.Case.Skip),
			Retry:       explainRetry(c.Case.Retry),
			Parallel:    explainParallel(c.Case.Parallel),
			Context:     explainContext(c.Case.Context),
			Hooks:       explainHooks(c.Case.Hooks),
			Runtime:     explainRuntime(c.Case.Runtime),
		}
	}

	return Explanation{
		Kind:      ExplanationKindConfig,
		Runner:    source.Runner,
		Case:      caseExplanation,
		Meta:      meta,
		Skip:      explainSkip(c.Skip),
		Retry:     explainRetry(retry),
		Parallel:  explainParallel(c.Parallel),
		Context:   explainContext(context),
		Fixtures:  sortedMapKeys(c.Fixtures.Registry),
		Resources: source.Resources,
		Hooks:     explainHooks(c.Hooks),
		Plugins:   plugins,
		Runtime:   explainRuntime(c.Runtime),
	}
}
