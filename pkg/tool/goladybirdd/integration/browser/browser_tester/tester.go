package browser_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"net/http/httptest"
	"testing"
)

type Tester struct {
	t       *testing.T
	service *browser.Service
	site    *httptest.Server
	tree    func() ([]*response.Context, error)
	typing  func(string, string) error
	create  func(bool) (string, error)
	close   func(string) error
	served  *model_context_server.Server
}
