package grant_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (r *Tester) Light(toggle string) {
	r.t.Helper()
	assert.FatalOnError(
		r.t,
		r.Mock.AddLabel(
			r.t.Context(),
			r.Session,
			goclaudedConstant.AllowLabel,
			toggle,
			"",
		),
	)
}
