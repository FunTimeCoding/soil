package command_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/client/mock_client"
	"testing"
)

type Tester struct {
	t       *testing.T
	Observe *mock_client.Client
	Log     *option.Log
}
