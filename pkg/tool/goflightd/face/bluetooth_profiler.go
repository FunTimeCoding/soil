package face

import "context"

type BluetoothProfiler interface {
	Devices(x context.Context) (map[string]string, error)
}
