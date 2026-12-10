package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Post() {
	m := common.Mattermost()
	x := context.Background()
	defer m.Close()
	m.MustPostDefault(x, "Hello friend")
}
