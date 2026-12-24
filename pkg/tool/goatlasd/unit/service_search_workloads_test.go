package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"testing"
)

func TestSearchWorkloadsRefusesEmptyName(t *testing.T) {
	v := service_tester.New(t)
	_, e := v.Service.SearchWorkloads(t.Context(), "")
	assert.String(t, "a workload search needs a name", e.Error())
}
