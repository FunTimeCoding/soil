package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"testing"
	"testing/fstest"
)

func TestIdentityWarningsForCliTool(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotest/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			"package constant\n\nimport \"github.com/funtimecoding/soil/pkg/identity\"\n\nvar Identity = identity.New(\"wrong\", \"test\", \"wrong\")\n",
		),
	}
	w := scan.IdentityWarnings(v, nil)
	assert.Integer(t, 1, len(w))
	assert.String(t, "identity_mismatch", w[0].Key)
}

func TestIdentityWarningsSkipsServices(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/constant/constant.go"] = &fstest.MapFile{
		Data: []byte(
			"package constant\n\nimport \"github.com/funtimecoding/soil/pkg/identity\"\n\nvar Identity = identity.New(\"wrong\", \"test\", \"wrong\")\n",
		),
	}
	v["pkg/tool/gotestd/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	assert.Integer(
		t,
		0,
		len(
			scan.IdentityWarnings(
				v,
				scan.Services(v, "test", audit_configuration.New()),
			),
		),
	)
}

func TestIdentityWarningsSkipsNoConstant(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotest/main.go"] = &fstest.MapFile{
		Data: []byte("package gotest\n"),
	}
	assert.Integer(t, 0, len(scan.IdentityWarnings(v, nil)))
}

func TestIdentityWarningsWithoutToolDirectory(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/alfa/alfa.go"] = &fstest.MapFile{Data: []byte("package alfa\n")}
	assert.Integer(t, 0, len(scan.IdentityWarnings(v, nil)))
}
