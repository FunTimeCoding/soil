package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_connection/refusal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

func TestStaleSnapshotWriteIsConflict(t *testing.T) {
	s := service_tester.New(t)
	d := connection.NewForeignChecked(s.Path("alfa"))
	defer errors.PanicClose(d)
	reader, e := d.Conn(t.Context())
	assert.NoError(t, e)
	defer errors.PanicClose(reader)
	_, e = reader.ExecContext(
		t.Context(),
		relationalConstant.FixtureBeginDeferred,
	)
	assert.NoError(t, e)
	defer func() {
		_, f := reader.ExecContext(
			t.Context(),
			relationalConstant.FixtureRollback,
		)
		assert.NoError(t, f)
	}()
	var count int
	assert.NoError(
		t,
		reader.QueryRowContext(
			t.Context(),
			"SELECT count(*) FROM pet",
		).Scan(&count),
	)
	s.Exec("alfa", "INSERT INTO owner (name) VALUES ('delta')")
	_, g := reader.ExecContext(
		t.Context(),
		"INSERT INTO owner (name) VALUES ('echo')",
	)
	assert.FatalNotNil(t, g)
	assert.True(t, conflict.Is(refusal.Classify(g)))
}
