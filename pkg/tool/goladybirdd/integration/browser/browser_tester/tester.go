package browser_tester

import (
	"context"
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
	tree    func(context.Context) ([]*response.Context, error)
	typing  func(context.Context, string, string) error
	create  func(context.Context, bool) (string, error)
	close   func(context.Context, string) error
	served  *model_context_server.Server
}
