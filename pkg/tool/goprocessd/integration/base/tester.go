package base

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/client"
	"testing"
)

type Tester struct {
	t            *testing.T
	Client       *client.Client
	Directory    string
	ProcfilePath string
	EnvrcPath    string
}
