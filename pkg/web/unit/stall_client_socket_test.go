package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStallClientSocketDialsPath(t *testing.T) {
	directory, e := os.MkdirTemp("/tmp", "socket")
	assert.NoError(t, e)
	t.Cleanup(func() { assert.NoError(t, os.RemoveAll(directory)) })
	path := filepath.Join(directory, "alfa.sock")
	l, f := net.Listen("unix", path)
	assert.NoError(t, f)
	s := httptest.NewUnstartedServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				_, g := w.Write([]byte("bravo"))
				assert.NoError(t, g)
			},
		),
	)
	s.Listener = l
	s.Start()
	defer s.Close()
	p := stall_client.New().Socket(path).Build()
	defer p.Close()
	b, g := requester_tester.New(t, "http://goprocessd/").
		WithClient(p.ExchangeClient()).
		Bytes(t.Context(), request.Get(constant.RootPath))
	assert.NoError(t, g)
	assert.String(t, "bravo", string(b))
}
