package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"testing"
	"testing/fstest"
)

func TestMissingSentryFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte("package main\n\nfunc main() {}\n"),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "missing_sentry", result[0].Key)
	assert.String(t, "cmd/gotest", result[0].Path)
}

func TestMissingSentryWithReporter(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package main\n\nimport \"github.com/funtimecoding/soil/pkg/errors/sentry/reporter\"\n\nfunc main() {\n\tr := reporter.New(\"gotest\")\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentryWithOptionalReporter(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package main\n\nimport \"github.com/funtimecoding/soil/pkg/errors/sentry/reporter\"\n\nfunc main() {\n\tr := reporter.NewOptional(\"gotest\")\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentryWithInstrument(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package main\n\nimport \"github.com/funtimecoding/soil/pkg/instrument\"\n\nfunc main() {\n\ts := instrument.New(constant.Identity)\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentryWithCommandLineInstrument(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package main\n\nimport \"github.com/funtimecoding/soil/pkg/instrument\"\n\nfunc main() {\n\ts := instrument.NewCommandLine(constant.Identity)\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentryWithOptionalCommandLineInstrument(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package main\n\nimport \"github.com/funtimecoding/soil/pkg/instrument\"\n\nfunc main() {\n\ts := instrument.NewOptionalCommandLine(constant.Identity)\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentryIgnoresToolPackage(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gotest/main.go"] = &fstest.MapFile{
		Data: []byte("package main\n\nfunc main() {\n\tgotest.Main()\n}\n"),
	}
	v["pkg/tool/gotest/main.go"] = &fstest.MapFile{
		Data: []byte(
			"package gotest\n\nimport \"github.com/funtimecoding/soil/pkg/errors/sentry/reporter\"\n\nfunc Main() {\n\tr := reporter.New(\"gotest\")\n}\n",
		),
	}
	result := scan.MissingSentry(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "cmd/gotest", result[0].Path)
}

func TestMissingSentrySkipsExample(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/example/main.go"] = &fstest.MapFile{Data: []byte("package main\n")}
	result := scan.MissingSentry(v)
	assert.Integer(t, 0, len(result))
}

func TestMissingSentrySorted(t *testing.T) {
	v := fstest.MapFS{}
	v["cmd/gobravo/main.go"] = &fstest.MapFile{Data: []byte("package main\n")}
	v["cmd/goalfa/main.go"] = &fstest.MapFile{Data: []byte("package main\n")}
	result := scan.MissingSentry(v)
	assert.Integer(t, 2, len(result))
	assert.String(t, "cmd/goalfa", result[0].Path)
	assert.String(t, "cmd/gobravo", result[1].Path)
}

func TestMissingSentryWithoutCommandDirectory(t *testing.T) {
	assert.Count(t, 0, scan.MissingSentry(fstest.MapFS{}))
}

func TestServicesWithoutToolDirectory(t *testing.T) {
	assert.Count(
		t,
		0,
		scan.Services(
			fstest.MapFS{},
			constant.FixtureAlfaRoot,
			audit_configuration.Load(""),
		),
	)
}
