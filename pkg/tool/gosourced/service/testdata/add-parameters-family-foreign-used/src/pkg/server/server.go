package server

import "net/http/httptest"

type Server struct {
	*httptest.Server
}
