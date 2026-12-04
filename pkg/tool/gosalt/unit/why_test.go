package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"github.com/funtimecoding/soil/pkg/salt/types/why_report"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestWhyReportsChains(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"why",
		"common.child",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
	)
	assert.Integer(t, 0, code)
	var r why_report.Report
	notation.MustDecode(output, &r, false)
	assert.String(t, "common.child", r.State)
	assert.String(t, "reached", r.Status)
	assert.Count(t, 1, r.Chains)
	assert.Strings(t, []string{"common", "common.child"}, r.Chains[0].States)
}

func TestWhyFactsNameSilentCause(t *testing.T) {
	s := command_tester.New(t)
	r := s.Why("evaluation", "jessie", "first.json")
	assert.Integer(t, 0, *r.Minions)
	assert.Count(t, 1, r.Chains)
	assert.False(t, r.Chains[0].Idle)
	assert.Any(
		t,
		[]*silent_edge.Edge{
			silent_edge.New("common", "include", "jessie", 6, 4),
		},
		r.Chains[0].NeverFires,
	)
	assert.Count(t, 0, r.Chains[0].Fails)
	r = s.Why("evaluation", "extra", "first.json")
	assert.Integer(t, 0, *r.Minions)
	assert.Strings(t, []string{"ubuntu"}, r.Chains[0].Fails)
	assert.Count(t, 0, r.Chains[0].NeverFires)
	r = s.Why("evaluation", "ubuntu", "first.json")
	assert.Integer(t, 1, *r.Minions)
	assert.Count(t, 0, r.Chains[0].Fails)
	r = s.Why("evaluation", "common", "first.json")
	assert.Integer(t, 4, *r.Minions)
	assert.Count(t, 0, r.Chains[0].NeverFires)
	assert.Count(t, 0, r.Chains[0].Fails)
}

func TestWhyFactsMarkIdleEntry(t *testing.T) {
	r := command_tester.New(t).Why("top_condition", "legacy", "first.json")
	assert.Integer(t, 0, *r.Minions)
	assert.Count(t, 1, r.Chains)
	assert.True(t, r.Chains[0].Idle)
}

func TestWhyFactsReadEveryStep(t *testing.T) {
	s := command_tester.New(t)
	r := s.Why("why_steps", "beta", "first.json")
	assert.Integer(t, 3, *r.Minions)
	assert.Count(t, 0, r.Chains[0].NeverFires)
	r = s.Why("why_steps", "delta", "first.json")
	assert.Integer(t, 0, *r.Minions)
	assert.Any(
		t,
		[]*silent_edge.Edge{silent_edge.New("alpha", "include", "gamma", 4, 4)},
		r.Chains[0].NeverFires,
	)
	assert.Count(t, 0, r.Chains[0].Fails)
	r = s.Why("why_steps", "zeta", "first.json")
	assert.Integer(t, 3, *r.Minions)
	assert.Count(t, 0, r.Chains[0].Fails)
}

func TestWhyFactsLeaveDeadEntriesUnmarked(t *testing.T) {
	r := command_tester.New(t).Why("state", "stagingonly", "first.json")
	assert.Count(t, 1, r.Chains)
	assert.False(t, r.Chains[0].Live)
	assert.False(t, r.Chains[0].Idle)
}

func TestWhyWithoutFactsCountsNoMinions(t *testing.T) {
	r := command_tester.New(t).Why("evaluation", "jessie")
	assert.True(t, r.Minions == nil)
	assert.Count(t, 0, r.Chains[0].NeverFires)
}

func TestWhyHonoursEnvironmentFlag(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"why",
		"stagingonly",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
		"--environment",
		"base,prod,staging",
	)
	assert.Integer(t, 0, code)
	var r why_report.Report
	notation.MustDecode(output, &r, false)
	assert.String(t, "reached", r.Status)
	assert.True(t, r.Chains[0].Live)
}

func TestWhyUnknownStateExits(t *testing.T) {
	_, failure, code := command_tester.New(t).Run(
		"why",
		"nonexistent",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "state not found: nonexistent\n", failure)
}
