package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"path/filepath"
	"testing"
)

func TestLiteSyncsFullByDefault(t *testing.T) {
	d := connection.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), constant.FixtureLiteFile),
	)
	defer errors.PanicClose(d)
	var level int
	assert.NoError(
		t,
		d.QueryRowContext(t.Context(), constant.FixtureSynchronous).Scan(&level),
	)
	assert.Integer(t, 2, level)
}

func TestLiteSynchronousNormalSyncsNormal(t *testing.T) {
	d := connection.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), constant.FixtureLiteFile),
		connection.WithSynchronousNormal(),
	)
	defer errors.PanicClose(d)
	var level int
	assert.NoError(
		t,
		d.QueryRowContext(t.Context(), constant.FixtureSynchronous).Scan(&level),
	)
	assert.Integer(t, 1, level)
}
