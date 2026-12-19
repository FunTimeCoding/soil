package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/callsign_reservation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/context_load"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/cruise_setting"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/fable_snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/impression_outbox"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/notification"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/rate_snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tracker_state"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	created := map[string]string{
		constant.OldCreateTimeColumn: constant.CreateTimeColumn,
	}
	updated := map[string]string{
		constant.OldUpdateTimeColumn: constant.UpdateTimeColumn,
	}

	for _, model := range []any{
		event.Stub(),
		message.Stub(),
		notification.Stub(),
		pulse.Stub(),
		rate_snapshot.Stub(),
		subscription.Stub(),
		summary.Stub(),
	} {
		schema.RenameColumns(d, model, created)
	}

	schema.RenameColumns(d, tracker_state.Stub(), updated)
	schema.RenameColumns(
		d,
		completion.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn:   constant.CreateTimeColumn,
			constant.OldCompleteTimeColumn: constant.CompleteTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		fable_snapshot.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
			constant.OldResetTimeColumn:  constant.ResetTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		cruise_setting.Stub(),
		map[string]string{
			constant.OldUpdateTimeColumn: constant.UpdateTimeColumn,
			constant.OldWakeTimeColumn:   constant.WakeTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		queue.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn:  constant.CreateTimeColumn,
			constant.OldPromoteTimeColumn: constant.PromoteTimeColumn,
			constant.OldConsumeTimeColumn: constant.ConsumeTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		session.Stub(),
		map[string]string{
			constant.OldLastPromptTimeColumn:   constant.LastPromptTimeColumn,
			constant.OldLastTurnEndTimeColumn:  constant.LastTurnEndTimeColumn,
			constant.OldStartTimeColumn:        constant.StartTimeColumn,
			constant.OldLastActivityTimeColumn: constant.LastActivityTimeColumn,
			constant.OldCloseTimeColumn:        constant.CloseTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		context_load.Stub(),
		map[string]string{constant.OldLoadTimeColumn: constant.LoadTimeColumn},
	)
	schema.RenameColumns(
		d,
		impression_outbox.Stub(),
		map[string]string{
			constant.OldCaptureTimeColumn: constant.CaptureTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		callsign_reservation.Stub(),
		map[string]string{
			constant.OldReserveTimeColumn: constant.ReserveTimeColumn,
		},
	)
}
