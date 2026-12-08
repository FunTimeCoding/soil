package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestRootRouteUncoveredFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(scan_tester.RootSpec()),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(constant.InterfacePath, h)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.RootRouteKey, s[0])
}

func TestRootRouteExplicitMountsClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(scan_tester.RootSpec()),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const RawPath = "/raw"
`,
		),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(constant.InterfacePath, h)
	g.OpenMount(route.Get(constant.MetricsPath), h)
	g.TokenMount(route.Get(testConstant.RawPath), h)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.RootRouteKey, s[0])
}

func TestRootRouteDaemonMountClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(scan_tester.RootSpec()),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			`package constant

const RawPath = "/raw"
`,
		),
	}
	v["pkg/tool/gotestd/daemon/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package daemon

func (d *Daemon) Mount(g *guard.Mux) {
	g.TokenMount(constant.InterfacePath, h)
	g.OpenMount(route.Get(constant.MetricsPath), h)
	g.TokenMount(route.Get(testConstant.RawPath), h)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.RootRouteKey, s[0])
}

func TestRootRouteSlashMountClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(scan_tester.RootSpec()),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(constant.Slash, h)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.RootRouteKey, s[0])
}
