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

func TestRawModelContextServerFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(
			`package model_context

func New(r face.Reporter) *Server {
	return &Server{
		server: server.NewMCPServer(
			"test",
			constant.DefaultVersion,
			server.WithToolCapabilities(true),
		),
	}
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.RawModelContextServerKey, s[0])
}

func TestRawModelContextServerClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(
			`package model_context

func New(
	r face.Reporter,
	t face.Recorder,
	version string,
) *Server {
	return &Server{
		server: server.New(
			constant.Identity,
			version,
		).WithRecorder(t).Server(),
	}
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.RawModelContextServerKey, s[0])
}
