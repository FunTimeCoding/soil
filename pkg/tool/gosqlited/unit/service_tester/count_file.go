package service_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/domain/sqlite_identifier"
)

func (o *Tester) CountFile(
	path string,
	table string,
) int {
	o.t.Helper()
	d := connection.NewForeignReading(path)
	defer errors.LogClose(d)
	var result int
	assert.NoError(
		o.t,
		d.QueryRow(
			fmt.Sprintf(constant.RowCountQuery, sqlite_identifier.Quote(table)),
		).Scan(&result),
	)

	return result
}
