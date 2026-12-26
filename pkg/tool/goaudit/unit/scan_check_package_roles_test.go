package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"strings"
	"testing"
	"testing/fstest"
)

func TestStrayPackageFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/kilo/kilo.go"] = &fstest.MapFile{
		Data: []byte("package kilo\n"),
	}
	s := scan_tester.New(t).One(v)
	scan_tester.New(t).Concern(constant.StrayPackageKey, s)
	assert.StringContains(
		t,
		"kilo",
		scan_tester.ConcernText(constant.StrayPackageKey, s),
	)
}

func TestRolesOnlyDaemonClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/domain/lima/lima.go"] = &fstest.MapFile{
		Data: []byte("package lima\n"),
	}
	scan_tester.New(t).NoConcern(
		constant.StrayPackageKey,
		scan_tester.New(t).One(v),
	)
}

func TestKeptStrayPackageQuietBesideUnlisted(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/kilo/kilo.go"] = &fstest.MapFile{
		Data: []byte("package kilo\n"),
	}
	v["pkg/tool/gotestd/lima/lima.go"] = &fstest.MapFile{
		Data: []byte("package lima\n"),
	}
	c := audit_configuration.New()
	c.StrayPackage = map[string][]string{"gotestd": {"kilo"}}
	result := scan.Services(v, "test", c)
	assert.Integer(t, 1, len(result))
	text := scan_tester.ConcernText(constant.StrayPackageKey, result[0])
	assert.StringContains(t, "lima", text)
	assert.False(t, strings.Contains(text, "kilo"))
}
