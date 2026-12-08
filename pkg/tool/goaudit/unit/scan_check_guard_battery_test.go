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

func TestGuardTestMissingFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.MissingGuardTestKey, s[0])
}

func TestGuardTestInIntegrationFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/integration/guard/guard_test.go"] = &fstest.MapFile{
		Data: []byte("package guard\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.MissingGuardTestKey, s[0])
}

func TestGuardTestInUnitClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	v["pkg/tool/gotestd/unit/guard_test.go"] = &fstest.MapFile{
		Data: []byte("package unit\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.MissingGuardTestKey, s[0])
}

func TestGuardTestUnguardedSkipped(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/worker/w.go"] = &fstest.MapFile{
		Data: []byte("package worker\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).NoConcern(constant.MissingGuardTestKey, s[0])
}
