package security_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
	"time"
)

func (o *Tester) SeedStartTimes(
	start time.Time,
	subjects ...string,
) {
	o.t.Helper()
	kinds := map[string][]string{}

	for _, v := range subjects {
		kind := constant.ConcernKinds[remediation_subject.Subject(v).Kind()]
		kinds[kind] = append(kinds[kind], v)
	}

	for kind, v := range kinds {
		_, e := start_time_store.New(o.mapper()).Put(
			o.t.Context(),
			kind,
			serviceConcernConstant.EmptySource,
			v,
			start,
		)
		assert.NoError(o.t, e)
	}
}
