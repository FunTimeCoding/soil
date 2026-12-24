package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Compact(
	sessionIdentifier string,
	phase constant.CompactionPhase,
	trigger string,
) {
	assert.NoError(
		o.t,
		o.Roster.RecordCompaction(
			o.t.Context(),
			sessionIdentifier,
			phase,
			trigger,
		),
	)
}
