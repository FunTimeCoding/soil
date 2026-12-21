package face

import "context"

type WirelessDiagnostics interface {
	Readings(x context.Context) (map[string]string, error)
}
