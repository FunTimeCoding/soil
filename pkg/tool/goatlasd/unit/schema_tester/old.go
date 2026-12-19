package schema_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"gorm.io/gorm"
	"testing"
)

func Old(t *testing.T) *gorm.DB {
	t.Helper()
	d := lite.NewMemory()

	for _, s := range []string{
		constant.FixtureOldWorkloadTable,
		constant.FixtureOldWorkloadRow,
		constant.FixtureOldWorkloadIndex,
		constant.FixtureOldLeaseTable,
		constant.FixtureOldLeaseRow,
		constant.FixtureOldLeaseIndex,
		constant.FixtureOldPowerStateTable,
		constant.FixtureOldPowerStateRow,
		constant.FixtureOldPowerStateIndex,
		constant.FixtureOldDependencyTable,
		constant.FixtureOldDependencyRow,
	} {
		errors.PanicOnError(d.Exec(s).Error)
	}

	return d
}
