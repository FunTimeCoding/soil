package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"slices"
)

func (o *Tester) Remaining() []string {
	o.t.Helper()
	d := connection.NewForeign(o.Profile)
	defer errors.PanicClose(d)
	r, e := d.Query(constant.CookieDomainsQuery)
	assert.FatalOnError(o.t, e)
	defer errors.PanicClose(r)
	result := []string{}

	for r.Next() {
		var v string
		assert.FatalOnError(o.t, r.Scan(&v))
		result = append(result, v)
	}

	slices.Sort(result)

	return result
}
