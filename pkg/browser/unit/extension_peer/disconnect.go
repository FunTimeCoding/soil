package extension_peer

import "github.com/funtimecoding/soil/pkg/errors"

func (x *Extension) Disconnect() {
	errors.Log(x.connection.CloseNow())
}
