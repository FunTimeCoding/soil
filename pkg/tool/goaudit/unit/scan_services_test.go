package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"testing"
	"testing/fstest"
)

func TestServicesDetectsCapabilities(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotestd/server/router.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gotestd/option/option.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gotestd/run.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	services := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 1, len(services))
	assert.String(t, "gotestd", services[0].Name)
	assert.Boolean(t, true, services[0].Server)
}

func TestServicesSkipsNonGoPrefix(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/other/server/router.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	services := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 0, len(services))
}

func TestServicesSkipsNoCapabilities(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gotest/main.go"] = &fstest.MapFile{
		Data: []byte("package gotest\n"),
	}
	services := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 0, len(services))
}

func TestServicesSorted(t *testing.T) {
	v := fstest.MapFS{}
	v["pkg/tool/gobravod/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/gobravod/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/gobravod/run.go"] = &fstest.MapFile{
		Data: []byte("package gobravod\n"),
	}
	v["pkg/tool/goalfad/server/r.go"] = &fstest.MapFile{
		Data: []byte("package server\n"),
	}
	v["pkg/tool/goalfad/option/o.go"] = &fstest.MapFile{
		Data: []byte("package option\n"),
	}
	v["pkg/tool/goalfad/run.go"] = &fstest.MapFile{
		Data: []byte("package goalfad\n"),
	}
	services := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(t, 2, len(services))
	assert.String(t, "goalfad", services[0].Name)
	assert.String(t, "gobravod", services[1].Name)
}
