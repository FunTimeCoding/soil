package schema_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"gorm.io/gorm"
	"testing"
)

func Old(t *testing.T) *gorm.DB {
	t.Helper()
	d := lite.NewMemory()

	for _, s := range []string{
		constant.FixtureOldFlagTable,
		constant.FixtureOldFlagRow,
		constant.FixtureOldSystemTable,
		constant.FixtureOldSystemRow,
	} {
		errors.PanicOnError(d.Exec(s).Error)
	}

	return d
}
