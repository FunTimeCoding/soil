package open_server_tester

import (
	"net/http"
	"testing"
)

type Tester struct {
	mux *http.ServeMux
	t   *testing.T
}
