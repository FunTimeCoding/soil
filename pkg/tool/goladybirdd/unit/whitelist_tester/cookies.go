package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"os"
)

func (o *Tester) Cookies(
	table string,
	domains ...string,
) {
	o.t.Helper()
	assert.FatalOnError(o.t, os.WriteFile(o.Profile, nil, 0o600))
	d := connection.NewForeign(o.Profile)
	defer errors.PanicClose(d)
	_, e := d.Exec(table)
	assert.FatalOnError(o.t, e)

	for _, v := range domains {
		_, f := d.Exec(constant.FixtureCookieInsert, v)
		assert.FatalOnError(o.t, f)
	}
}
