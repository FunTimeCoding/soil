package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestClientPropagatesAddition(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("propagate-parameters/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.ReadFunction(),
				},
				Propagate: new(true),
			},
		)
	assert.NoError(t, e)
	assert.StringContains(
		t,
		"f.Fetch(x, []string{f.Pair(x)})",
		system_tester.New(t).Read(s.Directory, "pkg/web/web.go"),
	)
}

func TestClientPropagatesAdditionWithinScope(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("propagate-parameters/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.ReadFunction(),
				},
				Propagate: new(true),
				Scope:     new([]string{"example/pkg/store"}),
			},
		)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "its package is outside the scope", e.Error())
}

func TestClientRejectsScopeWithoutPropagate(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture(
			service_tester.ServiceTestdata("propagate-parameters/src"),
		),
	)
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).
		PostParameterAddition(
			t.Context(),
			client.AdditionRequest{
				Module: constant.FixtureModule,
				Functions: []client.AdditionFunction{
					module_tester.ReadFunction(),
				},
				Scope: new([]string{"example/pkg/store"}),
			},
		)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "scope limits propagate", e.Error())
}
