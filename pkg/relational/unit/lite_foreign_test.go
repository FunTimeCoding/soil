package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/relational/unit/relational_tester"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"os"
	"path/filepath"
	"testing"
)

func TestForeignDatabaseLeftAsFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Application Support", "foreign.db")
	assert.FatalOnError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	d := connection.NewForeign(path)
	_, e := d.Exec(constant.FixtureCreateEvent)
	assert.FatalOnError(t, e)
	_, e = d.Exec(
		constant.FixtureInsertNotedEvent,
		stringsConstant.LowerAlfa,
		"2026-10-25 02:30:00+02:00",
		nil,
	)
	assert.FatalOnError(t, e)
	errors.PanicClose(d)
	again := connection.NewForeign(path)
	defer errors.PanicClose(again)
	assert.Strings(
		t,
		[]string{"2026-10-25 02:30:00+02:00"},
		relational_tester.TextColumn(again, constant.FixtureEventStoredTime),
	)
	var count int
	assert.FatalOnError(
		t,
		again.QueryRow(
			constant.LiteTableExistsQuery,
			constant.LiteUniversalTable,
		).Scan(&count),
	)
	assert.Integer(t, 0, count)
}

func TestForeignDatabaseLeavesForeignKeysUnchecked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foreign.db")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	d := connection.NewForeign(path)
	defer errors.PanicClose(d)
	_, e := d.Exec(constant.FixtureCreateParent)
	assert.FatalOnError(t, e)
	_, e = d.Exec(constant.FixtureCreateChild)
	assert.FatalOnError(t, e)
	_, e = d.Exec(constant.FixtureOrphanChild)
	assert.FatalOnError(t, e)
}

func TestForeignCheckedDatabaseRefusesOrphan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foreign.db")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	d := connection.NewForeignChecked(path)
	defer errors.PanicClose(d)
	_, e := d.Exec(constant.FixtureCreateParent)
	assert.FatalOnError(t, e)
	_, e = d.Exec(constant.FixtureCreateChild)
	assert.FatalOnError(t, e)
	_, e = d.Exec(constant.FixtureOrphanChild)
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "FOREIGN KEY constraint failed", e.Error())
}

func TestForeignReadingDatabaseRefusesWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foreign.db")
	assert.FatalOnError(t, os.WriteFile(path, nil, 0o600))
	w := connection.NewForeign(path)
	_, e := w.Exec(constant.FixtureCreateParent)
	assert.FatalOnError(t, e)
	errors.PanicClose(w)
	d := connection.NewForeignReading(path)
	defer errors.PanicClose(d)
	var count int
	assert.FatalOnError(
		t,
		d.QueryRow(constant.LiteTableExistsQuery, "parent").Scan(&count),
	)
	assert.Integer(t, 1, count)
	_, e = d.Exec(constant.FixtureCreateChild)
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "readonly", e.Error())
}

func TestForeignCheckedDatabaseMissingRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	d := connection.NewForeignChecked(path)
	defer errors.PanicClose(d)
	assert.Error(t, d.Ping())
	assert.False(t, system.FileExists(path))
}

func TestForeignDatabaseMissingRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	d := connection.NewForeign(path)
	defer errors.PanicClose(d)
	assert.Error(t, d.Ping())
	assert.False(t, system.FileExists(path))
}
