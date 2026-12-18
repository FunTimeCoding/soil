package callback

import (
	"context"
	"net/http"
)

type Server struct {
	parent     context.Context
	verbose    bool
	port       int
	server     *http.Server
	callbackCh chan string
	errorCh    chan error
}
