package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"time"
)

func (o *Tester) CreateMemory(p *save_option.Option) int64 {
	o.t.Helper()
	result, e := o.Store.CreateMemory(o.t.Context(), p, time.Now())
	assert.NoError(o.t, e)

	return result
}
