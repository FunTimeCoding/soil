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

func TestWarningMissingOption(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.MissingOptionKey, s[0])
}

func TestWarningMissingRun(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.MissingRunKey, s[0])
}

func TestWarningNoSuffix(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotest/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotest/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotest/run.go"] = &fstest.MapFile{
		Data: []byte("package gotest\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	scan_tester.New(t).Concern(constant.MissingSuffixKey, s[0])
}

func TestWarningRouteExists(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/route/r.go"] = &fstest.MapFile{
		Data: []byte("package route\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).Concern(
		constant.StaleRouteKey,
		scan.Services(v, "test", audit_configuration.New())[0],
	)
}

func TestWarningMissingMountGo(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/server.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).Concern(
		constant.MissingMountKey,
		scan.Services(v, "test", audit_configuration.New())[0],
	)
}

func TestWarningMissingAnswerMessage(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/mount.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).Concern(
		constant.MissingAnswerMessageKey,
		scan.Services(v, "test", audit_configuration.New())[0],
	)
}

func TestAnswerMessagePresentIsClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/mount.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/model_context/answer_message.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).NoConcern(
		constant.MissingAnswerMessageKey,
		scan.Services(v, "test", audit_configuration.New())[0],
	)
}

func TestCaptureFailAloneIsFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/model_context/mount.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/model_context/capture_fail.go"] = &fstest.MapFile{
		Data: []byte("package model_context\n"),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).Concern(
		constant.MissingAnswerMessageKey,
		scan.Services(v, "test", audit_configuration.New())[0],
	)
}

func TestCleanServiceNoConcerns(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			"package constant\n\nimport \"github.com/funtimecoding/soil/pkg/identity\"\n\nvar Identity = identity.New(\"gotestd\", \"test\", \"gotestd\")\n",
		),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	s := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(s))
	assert.Integer(t, 0, len(s[0].Concerns))
}
