package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/vfs"
	"testing"
	"testing/fstest"
)

func TestShortcutsAnswerOverAnyFileSystem(t *testing.T) {
	system := fstest.MapFS{
		"alfa.go":       {Data: []byte("package alfa\n")},
		"alfa/bravo.go": {Data: []byte("package bravo\n")},
		"charlie/delta": {Data: []byte("echo")},
	}
	assert.True(t, vfs.Exists(system, "alfa.go"))
	assert.False(t, vfs.Exists(system, "alfa"))
	assert.False(t, vfs.Exists(system, "foxtrot.go"))
	assert.True(t, vfs.DirectoryExists(system, "alfa"))
	assert.False(t, vfs.DirectoryExists(system, "alfa.go"))
	assert.String(t, "echo", vfs.ReadString(system, "charlie/delta"))
	assert.String(t, "", vfs.ReadString(system, "foxtrot.go"))
	assert.Strings(t, []string{"bravo.go"}, vfs.MustNames(system, "alfa"))
	assert.Strings(
		t,
		[]string{"alfa.go", "alfa/bravo.go", "charlie/delta"},
		vfs.Files(system),
	)
}

func TestFilesBeneathKeepsToDirectory(t *testing.T) {
	system := fstest.MapFS{
		"alfa.go":               {Data: []byte("package alfa\n")},
		"alfa/bravo.go":         {Data: []byte("package bravo\n")},
		"alfa/charlie/delta.go": {Data: []byte("package charlie\n")},
		"alfabet/echo.go":       {Data: []byte("package alfabet\n")},
	}
	assert.Strings(
		t,
		[]string{"alfa/bravo.go", "alfa/charlie/delta.go"},
		vfs.FilesBeneath(system, "alfa"),
	)
	assert.Strings(t, nil, vfs.FilesBeneath(system, "foxtrot"))
	assert.Strings(t, nil, vfs.FilesBeneath(system, "alfa.go"))
}
