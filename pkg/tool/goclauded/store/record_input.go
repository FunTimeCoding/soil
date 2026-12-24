package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
	"time"
)

func recordInput(
	d *gorm.DB,
	identifier uint,
	kind constant.InputKind,
	channel constant.InputChannel,
	value string,
	at time.Time,
) error {
	return d.Model(decision.Stub()).Where("identifier = ?", identifier).Updates(
		map[string]any{
			"state":         constant.StateDecided,
			"input_kind":    kind,
			"input_channel": channel,
			"input":         value,
			"input_time":    at,
		},
	).Error
}
