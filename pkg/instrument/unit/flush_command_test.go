package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/instrument/unit/sentry_receiver"
	"github.com/funtimecoding/soil/pkg/instrument/unit/telemetry_receiver"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"testing"
)

func TestFlushRecordsBegunCommandAsSuccess(t *testing.T) {
	sentry_receiver.New(t)
	received := telemetry_receiver.New(t)
	i := instrument.NewCommandLine(
		context.Background(),
		identity.New(
			stringsConstant.LowerAlfa,
			stringsConstant.LowerAlfa,
			stringsConstant.LowerAlfa,
		),
	)
	func() {
		defer func() { i.Flush(recover()) }()
		i.BeginCommand(stringsConstant.LowerAlfa)
	}()
	assert.Strings(t, []string{"success"}, received.Outcomes())
}

func TestFlushLeavesRecordedCommandAtOneRecord(t *testing.T) {
	sentry_receiver.New(t)
	received := telemetry_receiver.New(t)
	i := instrument.NewCommandLine(
		context.Background(),
		identity.New(
			stringsConstant.LowerAlfa,
			stringsConstant.LowerAlfa,
			stringsConstant.LowerAlfa,
		),
	)
	func() {
		defer func() { i.Flush(recover()) }()
		i.BeginCommand(stringsConstant.LowerAlfa)
		i.RecordCommand(stringsConstant.LowerAlfa)
	}()
	assert.Strings(t, []string{"success"}, received.Outcomes())
}
