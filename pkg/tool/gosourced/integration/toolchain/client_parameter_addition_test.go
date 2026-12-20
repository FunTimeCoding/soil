package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestClientAddsParameterAcrossFamily(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("add-parameters-family/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.StartFunction("t.Context()"),
				},
			},
		)
	assert.FatalOnError(t, e)
	assert.StringContains(
		t,
		"r.clock.Start(x)",
		system_tester.New(t).Read(s.Directory, "pkg/runner/runner.go"),
	)
	assert.StringContains(
		t,
		"w.Start(t.Context())",
		system_tester.New(t).Read(s.Directory, "pkg/use/check.go"),
	)
}

func TestClientDryRunListsFamilyWithoutWriting(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("add-parameters-family/src"),
		),
	)
	before := rewrite_tester.New(t).DirectoryTree(s.Directory)
	dryRun := true
	r, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.StartFunction("t.Context()"),
				},
				DryRun: &dryRun,
			},
		)
	assert.FatalOnError(t, e)
	var family []string

	for _, c := range r.Concerns {
		if c.Key == constant.ConcernFamily {
			family = append(family, c.Text)
		}
	}

	assert.Count(t, 4, family)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(s.Directory))
}

func TestClientAnswersRefusedAdditionWithEveryRefusal(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("add-parameters-family-refused/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.StartFunction("t.Context()"),
				},
			},
		)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "argument t.Context() does not resolve", e.Error())
}

func TestClientAnswersAdditionInUnknownModuleAsNotFound(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("add-parameters-family/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: "missing",
				Functions: []client.AdditionFunction{
					module_tester.StartFunction(),
				},
			},
		)
	assert.True(t, not_found.Is(e))
}
