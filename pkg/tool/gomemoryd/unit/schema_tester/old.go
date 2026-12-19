package schema_tester

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"testing"
)

func Old(t *testing.T) *sql.DB {
	t.Helper()
	d := connection.NewMemory()
	t.Cleanup(func() { errors.PanicClose(d) })

	for _, s := range []string{
		constant.FixtureOldMemoryTable,
		constant.FixtureOldMemoryRow,
		constant.FixtureOldVersionTable,
		constant.FixtureOldVersionRow,
		constant.FixtureOldRelationTable,
		constant.FixtureOldImpressionTable,
		constant.FixtureOldImpressionRow,
	} {
		_, e := d.Exec(s)
		errors.PanicOnError(e)
	}

	return d
}
