package stop_tester

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"testing"
)

type Tester struct {
	t      *testing.T
	served *model_context_server.Server
}
