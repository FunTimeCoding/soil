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

func TestWebArgumentPortFlagged(t *testing.T) {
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
	v["pkg/tool/gotestd/main.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Main() {
	a := argument.NewInstance(constant.Identity)
	a.Integer(argumentConstant.Port, web.ListenPort, web.PortUsage)
	a.Parse(version, gitHash, buildDate)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.WebArgumentKey, s[0])
}

func TestWebArgumentMetricPortFlagged(t *testing.T) {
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
	v["pkg/tool/gotestd/main.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Main() {
	a := argument.NewInstance(constant.Identity)
	a.Web()
	a.Integer(argumentConstant.MetricPort, metric.Port, metric.PortUsage)
	a.Parse(version, gitHash, buildDate)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.WebArgumentKey, s[0])
}

func TestWebArgumentClean(t *testing.T) {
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
	v["pkg/tool/gotestd/main.go"] = &fstest.MapFile{
		Data: []byte(
			`package gotestd

func Main() {
	a := argument.NewInstance(constant.Identity)
	a.Web()
	a.Metric()
	a.Integer(argumentConstant.Interval, 5, "Poll interval")
	a.Parse(version, gitHash, buildDate)
}
`,
		),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.WebArgumentKey, s[0])
}
