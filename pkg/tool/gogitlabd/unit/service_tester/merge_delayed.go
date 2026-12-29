package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
)

func (o *Tester) MergeDelayed() []error {
	o.t.Helper()
	s := o.Service().WithDelayedMerge(
		constant.FixtureMergeLabel,
		constant.DelayedMergeAge,
		logger.New(o.t.Context()),
	)
	assert.Count(o.t, 0, s.RefreshStaleRequests(o.t.Context()))

	return s.MergeDelayed(o.t.Context())
}
