package record

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"

func (r *Record) KeyPlace() constant.KeyPlace {
	if r.Key != "" {
		return constant.KeyHeld
	}

	if r.VaultKey != "" {
		return constant.KeyVault
	}

	return constant.KeyOffline
}
