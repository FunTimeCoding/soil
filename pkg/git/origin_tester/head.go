package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func (o *Origin) Head() string {
	o.t.Helper()
	r, e := o.repository.Head()
	assert.FatalOnError(o.t, e)

	return r.Hash().String()[:constant.HashLength]
}
