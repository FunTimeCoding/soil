package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (o *Tester) CookiePath(
	domain string,
	path string,
) {
	o.t.Helper()
	d := connection.NewForeign(o.Profile)
	defer errors.PanicClose(d)
	_, e := d.Exec(constant.FixtureCookiePathInsert, domain, path)
	assert.FatalOnError(o.t, e)
}
