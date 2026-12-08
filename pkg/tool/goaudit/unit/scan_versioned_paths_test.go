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

func TestVersionedPathFlagged(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(
			"---\nopenapi: \"3.0.0\"\ninfo:\n  title: gotestd\n  version: 1.0.0\npaths:\n  /api/v1/things:\n    get: {}\n  /api/status:\n    get: {}\n",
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
	scan_tester.New(t).Concern(constant.VersionedPathKey, s[0])
}

func TestVersionedPathClean(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/generated/server/openapi.yaml"] = &fstest.MapFile{
		Data: []byte(
			"---\nopenapi: \"3.0.0\"\ninfo:\n  title: gotestd\n  version: 1.0.0\npaths:\n  /api/things:\n    get: {}\n  /api/views:\n    get: {}\n  /api/versions:\n    get: {}\n",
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
	scan_tester.New(t).NoConcern(constant.VersionedPathKey, s[0])
}
