package inspection_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/finding"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/option"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func Read(
	t *testing.T,
	paths []string,
) []*finding.Finding {
	t.Helper()
	o := option.New(
		fixture.Path(
			systemConstant.InspectionPath,
			constant.FixtureInspectionRepository,
		),
		fixture.Path(systemConstant.InspectionPath, "export"),
	)
	o.Paths = paths
	result, e := inspection_export.Read(o)
	assert.NoError(t, e)

	return result
}
