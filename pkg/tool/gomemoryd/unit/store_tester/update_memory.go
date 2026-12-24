package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"time"
)

func (o *Tester) UpdateMemory(
	identifier int64,
	option *save_option.Option,
) {
	o.t.Helper()
	_, e := o.Store.UpdateMemory(o.t.Context(), identifier, option, time.Now())
	assert.NoError(o.t, e)
}
