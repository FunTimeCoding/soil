package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/gitlab/mock_client"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	vault "github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	"testing"
	"time"
)

type Tester struct {
	Forge    *mock_client.Client
	Reporter *memory.Memory
	Clock    func() time.Time
	service  *service.Service
	atlas    *atlas.Client
	vault    *vault.Client
	t        *testing.T
}
