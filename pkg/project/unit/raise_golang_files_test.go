package unit

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/project"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"testing"
)

func TestRaiseGolangFilesRewritesListed(t *testing.T) {
	d := t.TempDir()
	system.SaveFile(
		filepath.Join(d, soil.ContainerFile),
		"FROM golang:1.27.5-alpine\n",
	)
	system.SaveFile(filepath.Join(d, "other"), "FROM golang:1.27.5-alpine\n")
	project.RaiseGolangFiles(
		d,
		[]string{soil.ContainerFile},
		semver.New("1.27.6"),
	)
	assert.String(
		t,
		"FROM golang:1.27.6-alpine\n",
		system.MustReadFile(d, soil.ContainerFile),
	)
	assert.String(
		t,
		"FROM golang:1.27.5-alpine\n",
		system.MustReadFile(d, "other"),
	)
}

func TestMissingFilesNamesAbsent(t *testing.T) {
	d := t.TempDir()
	system.SaveFile(filepath.Join(d, "present"), "")
	assert.Strings(
		t,
		[]string{"absent"},
		project.MissingFiles(d, []string{"present", "absent"}),
	)
}

func TestMissingFilesNoneAbsent(t *testing.T) {
	d := t.TempDir()
	system.SaveFile(filepath.Join(d, "present"), "")
	assert.Count(t, 0, project.MissingFiles(d, []string{"present"}))
}
