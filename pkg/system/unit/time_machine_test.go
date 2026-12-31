package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/face"
	"github.com/funtimecoding/soil/pkg/system/macos/time_machine"
	"github.com/funtimecoding/soil/pkg/system/macos/time_machine/mock_client"
	"github.com/funtimecoding/soil/pkg/system/unit/time_machine_tester"
	"testing"
	"time"
)

func TestTimeMachineClientFace(t *testing.T) {
	assert.Count(
		t,
		2,
		[]face.TimeMachineClient{time_machine.New(), mock_client.New()},
	)
}

func TestTimeMachineBackupInactive(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(
		constant.TimeMachine,
		`printf '{\n    Percent = "-1";\n    Running = 0;\n}\n'`,
	)
	active, e := time_machine.New().BackupActive(t.Context())
	assert.NoError(t, e)
	assert.False(t, active)
}

func TestTimeMachineBackupActive(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(
		constant.TimeMachine,
		`printf '{\n    BackupPhase = Copying;\n    Running = 1;\n}\n'`,
	)
	active, e := time_machine.New().BackupActive(t.Context())
	assert.NoError(t, e)
	assert.True(t, active)
}

func TestTimeMachineUnknownStatusFails(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(constant.TimeMachine, `echo "{}"`)
	_, e := time_machine.New().BackupActive(t.Context())
	assert.Error(t, e)
}

func TestTimeMachineReferences(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(
		constant.Defaults,
		`printf '  ReferenceLocalSnapshotDate = "2026-12-31 07:50:04 +0000";\n  ReferenceLocalSnapshotDate = "2026-12-30 06:33:34 +0000";\n'`,
	)
	references, e := time_machine.New().References(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, references)
	assert.True(
		t,
		references[0].Equal(time.Date(2026, 12, 31, 7, 50, 4, 0, time.UTC)),
	)
}

func TestTimeMachineSettingsWithoutReference(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(constant.Defaults, `echo "{ AutoBackup = 1; }"`)
	references, e := time_machine.New().References(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, references)
}

func TestTimeMachineSnapshotsInLocalTime(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(
		constant.TimeMachine,
		`printf 'Snapshot dates for disk /:\n2026-12-30-073334\n2026-12-31-085004\n'`,
	)
	snapshots, e := time_machine.New().Snapshots(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, snapshots)
	assert.True(
		t,
		snapshots[1].Equal(time.Date(2026, 12, 31, 8, 50, 4, 0, time.Local)),
	)
}

func TestTimeMachineDeletesOneDate(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(constant.TimeMachine, `echo "$@" > "$(dirname "$0")/arguments"`)
	assert.NoError(
		t,
		time_machine.New().DeleteSnapshot(
			t.Context(),
			time.Date(2026, 12, 30, 7, 33, 34, 0, time.Local),
		),
	)
	assert.String(t, "deletelocalsnapshots 2026-12-30-073334", o.Arguments())
}

func TestTimeMachineCommandFailure(t *testing.T) {
	o := time_machine_tester.New(t)
	o.Script(constant.TimeMachine, "exit 80")
	_, e := time_machine.New().Snapshots(t.Context())
	assert.Error(t, e)
	assert.Error(t, time_machine.New().DeleteSnapshot(t.Context(), time.Now()))
}
