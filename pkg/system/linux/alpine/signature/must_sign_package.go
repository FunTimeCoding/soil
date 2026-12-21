package signature

import (
	"crypto/rsa"
	"github.com/funtimecoding/soil/pkg/errors"
)

func MustSignPackage(
	apkPath string,
	privateKey *rsa.PrivateKey,
	keyName string,
) {
	errors.Panic(SignPackage(apkPath, privateKey, keyName))
}
