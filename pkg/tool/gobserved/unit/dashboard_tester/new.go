package dashboard_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		t:          t,
		dashboards: dashboard.Load(fixture.Path(systemConstant.GrafanaPath)),
	}
}
