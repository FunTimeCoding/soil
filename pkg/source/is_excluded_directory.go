package source

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func IsExcludedDirectory(name string) bool {
	return name == systemConstant.TestdataPath ||
		name == systemConstant.VendorPath ||
		strings.HasPrefix(name, stringsConstant.Underscore) ||
		name != soil.CurrentDirectory &&
			strings.HasPrefix(name, soil.CurrentDirectory)
}
