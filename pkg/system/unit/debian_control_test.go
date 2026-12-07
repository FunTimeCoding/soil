package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/package_tester"
	"os"
	"path/filepath"
	"testing"
)

func TestDebianControlReadFromGnuZipPackage(t *testing.T) {
	c := debian.ReadControl(
		package_tester.New(t).Package(
			constant.DebianGnuZipExtension,
			"Package: alfa\nVersion: 1.2.3\nArchitecture: amd64\n",
		),
	)
	assert.String(t, "alfa", c.Package)
	assert.String(t, "1.2.3", c.Version)
}

func TestDebianControlReadFromXzPackage(t *testing.T) {
	c := debian.ReadControl(
		package_tester.New(t).Package(
			constant.DebianXzExtension,
			"Package: bravo\nVersion: 2.3.4\n",
		),
	)
	assert.String(t, "bravo", c.Package)
	assert.String(t, "2.3.4", c.Version)
}

func TestDebianControlContinuationLineNotField(t *testing.T) {
	c := debian.ReadControl(
		package_tester.New(t).Package(
			constant.DebianGnuZipExtension,
			"Package: charlie\nDescription: short\n Package: delta\nVersion: 3.0\n",
		),
	)
	assert.String(t, "charlie", c.Package)
}

func TestDebianControlWithoutArchiveMagicRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plain.deb")
	assert.FatalOnError(t, os.WriteFile(path, []byte("not an archive"), 0o644))
	assert.PanicContains(
		t,
		"not a Debian package",
		func() { debian.ReadControl(path) },
	)
}

func TestDebianControlUnsupportedCompressionRefused(t *testing.T) {
	path := package_tester.New(t).Package(".zst", "Package: echo\nVersion: 1\n")
	assert.PanicContains(
		t,
		"unsupported control compression: control.tar.zst",
		func() { debian.ReadControl(path) },
	)
}

func TestDebianControlWithoutVersionRefused(t *testing.T) {
	path := package_tester.New(t).Package(
		constant.DebianGnuZipExtension,
		"Package: foxtrot\n",
	)
	assert.PanicContains(
		t,
		"control file names no package or no version",
		func() { debian.ReadControl(path) },
	)
}
