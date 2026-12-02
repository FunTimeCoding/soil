package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (o *Tester) JournalMode(name string) string {
	o.t.Helper()
	d := connection.NewForeignReading(o.Path(name))
	defer errors.LogClose(d)
	var result string
	assert.FatalOnError(
		o.t,
		d.QueryRow(constant.JournalModeQuery).Scan(&result),
	)

	return result
}
