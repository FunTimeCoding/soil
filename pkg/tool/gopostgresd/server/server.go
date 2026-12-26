package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"net/http"
)

type Server struct {
	catalog       *catalog.Service
	query         *query.Service
	backup        *backup.Service
	inventory     *postgres_instance.Inventory
	reporter      face.Reporter
	interfaceTree http.Handler
}
