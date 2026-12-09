package dashboard_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"testing"
)

type Tester struct {
	t          *testing.T
	dashboards []*dashboard.Dashboard
}
