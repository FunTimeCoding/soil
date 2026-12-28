package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/check"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/diff"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/reference"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
	"net/http"
)

type Server struct {
	usage         *usage.Service
	reference     *reference.Service
	check         *check.Service
	diff          *diff.Service
	module        *module.Service
	workspace     *workspace.Service
	symbol        *symbol.Service
	reporter      face.Reporter
	interfaceTree http.Handler
}
