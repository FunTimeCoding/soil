package identity_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
)

func route(path string) string {
	return fmt.Sprintf(path, constant.FixtureTenant)
}
