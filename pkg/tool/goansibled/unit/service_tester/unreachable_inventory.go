package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
)

func (o *Tester) UnreachableInventory() {
	o.Option.Inventory = func() face.Client {
		return client.New(
			locator.New("localhost").Port(1).Insecure(),
			bearer.New(constant.FixtureToken),
		)
	}
}
