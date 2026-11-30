package service_tester

import (
	ladybirdMock "github.com/funtimecoding/soil/pkg/browser/ladybird/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	gocredentialdMock "github.com/funtimecoding/soil/pkg/tool/gocredentiald/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"testing"
)

type Tester struct {
	Client     *ladybirdMock.Client
	Credential *gocredentialdMock.Client
	Reporter   *memory.Memory
	service    *browser.Service
	t          *testing.T
}
