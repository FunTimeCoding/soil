package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/save_tester"
)

func (o *Tester) CreateBased() *memory_record.Memory {
	o.t.Helper()
	p := save_tester.Scoped("based entry", "")
	p.Base = new("doc")
	p.Metadata = map[string]string{"kind": "mechanism"}
	m, e := o.Service().CreateMemory(o.t.Context(), p)
	assert.NoError(o.t, e)

	return m
}
