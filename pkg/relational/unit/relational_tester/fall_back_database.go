package relational_tester

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"time"
)

func FallBackDatabase() *sql.DB {
	m := lite.NewMemory()
	d, e := m.DB()
	errors.Panic(e)
	_, e = d.Exec(constant.FixtureCreateEvent)
	errors.Panic(e)
	_, e = d.Exec(
		constant.FixtureInsertEvent,
		stringsConstant.LowerAlfa,
		time.Date(2026, 10, 25, 2, 30, 0, 0, time.FixedZone("", 2*60*60)),
	)
	errors.Panic(e)
	_, e = d.Exec(
		constant.FixtureInsertEvent,
		stringsConstant.LowerCharlie,
		time.Date(2026, 10, 25, 2, 30, 0, 0, time.FixedZone("", 60*60)),
	)
	errors.Panic(e)

	return d
}
