package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"testing"
)

func TestAnyScopeFindsScopedRow(t *testing.T) {
	assert.True(
		t,
		component.AnyScope(
			[]*workload.Workload{
				collector_tester.NewScopelessWorkload(
					constant.SourceProcess,
					constant.FixtureService,
				),
				collector_tester.NewWorkload(
					constant.SourceKubernetes,
					constant.FixturePeerService,
				),
			},
		),
	)
}

func TestAnyScopeRefusesUnscopedSource(t *testing.T) {
	assert.False(
		t,
		component.AnyScope(
			[]*workload.Workload{
				collector_tester.NewScopelessWorkload(
					constant.SourceProcess,
					constant.FixtureService,
				),
			},
		),
	)
}
