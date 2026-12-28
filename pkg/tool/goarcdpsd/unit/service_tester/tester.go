package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"testing"
	"time"
)

type Tester struct {
	Logs     string
	Raid     *mock_client.Client
	Reporter *memory.Memory
	Time     time.Time
	client   func() face.Client
	t        *testing.T
}
