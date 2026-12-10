package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientReachesServer(t *testing.T) {
	s := base.New(t)
	assert.FatalOnError(t, s.Client().Reachable(context.Background()))
}

func TestClientReachableRefusesWrongToken(t *testing.T) {
	s := base.New(t)
	c := client.New(
		locator.NewOrigin(
			fmt.Sprintf("http://localhost:%d", s.ContextServer.Port),
		),
		bearer.New("wrong"),
	)
	defer c.Close()
	assert.Error(t, c.Reachable(context.Background()))
}

func TestClientAddressNamesHostAndPort(t *testing.T) {
	s := base.New(t)
	assert.String(
		t,
		fmt.Sprintf("localhost:%d", s.ContextServer.Port),
		s.Client().Address(),
	)
}
