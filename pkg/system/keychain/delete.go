package keychain

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Delete(
	x context.Context,
	service string,
	account string,
) (bool, error) {
	r := run.New().NoPanic()
	r.Start(
		x,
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
