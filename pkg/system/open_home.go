package system

import "os"

func OpenHome(
	home string,
	subPath string,
) *os.File {
	return Open(HomePath(home, subPath))
}
