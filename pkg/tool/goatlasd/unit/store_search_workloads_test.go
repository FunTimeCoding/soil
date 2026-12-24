package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/store_tester"
	"testing"
	"time"
)

func TestSearchWorkloadsMatchesPartOfName(t *testing.T) {
	o := store_tester.New(t)
	now := time.Now()
	o.Save(constant.SourceKubernetes, "gitlab-runner", now)
	o.Save(constant.SourceKubernetes, "gitlab", now)
	o.Save(constant.SourceProcess, "goqueryd", now)
	v, e := o.Store.SearchWorkloads(t.Context(), "gitlab")
	assert.NoError(t, e)
	assert.Count(t, 2, v)
	assert.String(t, "gitlab", v[0].Name)
	assert.String(t, "gitlab-runner", v[1].Name)
}

func TestWorkloadsWithoutFilterCarriesEverything(t *testing.T) {
	o := store_tester.New(t)
	now := time.Now()
	o.Save(constant.SourceKubernetes, "gitlab", now)
	o.Save(constant.SourceProcess, "goqueryd", now)
	v, e := o.Store.Workloads(t.Context(), workload_filter.New())
	assert.NoError(t, e)
	assert.Count(t, 2, v)
}

func TestSearchWorkloadsRefusesAbsentName(t *testing.T) {
	o := store_tester.New(t)
	o.Save(constant.SourceKubernetes, "gitlab", time.Now())
	v, e := o.Store.SearchWorkloads(t.Context(), "nowhere")
	assert.NoError(t, e)
	assert.Count(t, 0, v)
}
