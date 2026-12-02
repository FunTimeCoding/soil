package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
)

func (o *Tester) Exec(
	name string,
	statements ...string,
) {
	o.t.Helper()
	d := connection.NewForeignChecked(o.Path(name))
	defer errors.LogClose(d)

	for _, s := range statements {
		_, e := d.Exec(s)
		assert.FatalOnError(o.t, e)
	}
}
