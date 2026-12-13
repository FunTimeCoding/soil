package command_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/client/mock_client"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{t: t, Observe: mock_client.New(), Log: option.New()}
}
