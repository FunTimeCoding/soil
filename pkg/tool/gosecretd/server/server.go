package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/service"
	webFace "github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
)

type Server struct {
	service       *service.Service
	reporter      face.Reporter
	interfaceTree http.Handler
	verifier      webFace.TokenVerifier
}
