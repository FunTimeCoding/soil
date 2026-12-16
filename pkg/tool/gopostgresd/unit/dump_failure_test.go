package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/dump_tester"
	"testing"
)

func TestDumpRefusedIsUnreachable(t *testing.T) {
	e := dump_tester.Failing(
		t,
		`pg_dump: error: connection to server at "server.test", port 5432 failed: Connection refused`,
	)
	assert.True(t, unreachable.Is(e))
	assert.String(t, "server.test:5432: connection refused", e.Error())
}

func TestDumpUnknownHostIsUnreachable(t *testing.T) {
	e := dump_tester.Failing(
		t,
		`pg_dump: error: could not translate host name "server.test" to address: Name does not resolve`,
	)
	assert.True(t, unreachable.Is(e))
}

func TestDumpTimeoutExpiredIsTimeout(t *testing.T) {
	e := dump_tester.Failing(
		t,
		`pg_dump: error: connection to server at "server.test", port 5432 failed: timeout expired`,
	)
	assert.True(t, timeout.Is(e))
}

func TestDumpServerClosingIsDropped(t *testing.T) {
	e := dump_tester.Failing(
		t,
		"pg_dump: error: Dumping the contents of table \"alfa\" failed: PQgetCopyData() failed.\npg_dump: detail: server closed the connection unexpectedly",
	)
	assert.True(t, dropped.Is(e))
}

func TestDumpRefusedLoginStaysUnclassified(t *testing.T) {
	e := dump_tester.Failing(
		t,
		`pg_dump: error: connection to server at "server.test", port 5432 failed: FATAL:  password authentication failed for user "alfa"`,
	)
	assert.Error(t, e)
	assert.Nil(t, connection.Classify(e))
}
