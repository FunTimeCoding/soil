package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"net/http"
)

type Server struct {
	catalog       *catalog.Service
	query         *query.Service
	backup        *backup.Service
	inventory     *sqlite_instance.Inventory
	reporter      face.Reporter
	interfaceTree http.Handler
}
