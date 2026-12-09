package keychain

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Delete(
	service string,
	account string,
) (bool, error) {
	r := run.New().NoPanic()
	r.Start(
		constant.KeychainCommand,
		constant.KeychainDelete,
		"-s",
		service,
		"-a",
		account,
	)

	if r.Exit == constant.KeychainNotFoundExit {
		return false, nil
	}

	if r.Error != nil {
		return false, r.Error
	}

	return true, nil
}
