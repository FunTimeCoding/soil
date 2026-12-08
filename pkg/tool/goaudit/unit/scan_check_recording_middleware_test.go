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

func TestRecordingMiddlewareNilFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/s.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(
		constant.InterfacePath,
		generated.HandlerFromMux(
			generated.NewStrictHandler(server.New(s, r), nil),
			http.NewServeMux(),
		),
	)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.StrictMiddlewareKey, s[0])
}

func TestRecordingMiddlewareDaemonMountFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/s.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/daemon/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package daemon

func (d *Daemon) Mount(g *guard.Mux) {
	g.TokenMount(
		constant.InterfacePath,
		generated.HandlerFromMux(
			generated.NewStrictHandler(server.New(s, r), nil),
			http.NewServeMux(),
		),
	)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.StrictMiddlewareKey, s[0])
}

func TestRecordingMiddlewareInlineFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/s.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(
		constant.InterfacePath,
		generated.HandlerFromMux(
			generated.NewStrictHandler(
				server.New(s, r),
				[]generated.StrictMiddlewareFunc{
					func(
						f generated.StrictHandlerFunc,
						operation string,
					) generated.StrictHandlerFunc {
						return f
					},
				},
			),
			http.NewServeMux(),
		),
	)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.StrictMiddlewareKey, s[0])
}

func TestRecordingMiddlewareClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/s.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Mount(g *guard.Mux) {
	g.TokenMount(
		constant.InterfacePath,
		generated.HandlerFromMux(
			generated.NewStrictHandler(
				server.New(s, r),
				[]generated.StrictMiddlewareFunc{
					web.RecordingMiddleware[generated.StrictHandlerFunc](t),
				},
			),
			http.NewServeMux(),
		),
	)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.StrictMiddlewareKey, s[0])
}
