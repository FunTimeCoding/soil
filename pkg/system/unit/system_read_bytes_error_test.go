package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestReadBytesReturnsContent(t *testing.T) {
	base := t.TempDir()
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(base, "alfa"), []byte("bravo"), 0o600),
	)
	b, e := system.ReadBytes(base, "alfa")
	assert.FatalOnError(t, e)
	assert.String(t, "bravo", string(b))
}

func TestReadBytesMissingFileIsNotExist(t *testing.T) {
	_, e := system.ReadBytes(t.TempDir(), "alfa")
	assert.True(t, errors.Is(e, fs.ErrNotExist))
}

func TestReadBytesMissingBaseIsNotExist(t *testing.T) {
	_, e := system.ReadBytes(filepath.Join(t.TempDir(), "absent"), "alfa")
	assert.True(t, errors.Is(e, fs.ErrNotExist))
}

func TestReadBytesRefusesEscapingName(t *testing.T) {
	parent := t.TempDir()
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(parent, "outside"), []byte("bravo"), 0o600),
	)
	base := filepath.Join(parent, "base")
	assert.FatalOnError(t, os.Mkdir(base, 0o700))
	_, e := system.ReadBytes(
		base,
		filepath.Join(soil.ParentDirectory, "outside"),
	)
	assert.NotNil(t, e)
}
