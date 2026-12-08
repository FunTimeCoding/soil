package client_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func New(
	t *testing.T,
	address string,
) face.Client {
	t.Helper()
	result := client.New(locator.NewOrigin(address), bearer.New(""))
	t.Cleanup(result.Close)

	return result
}
