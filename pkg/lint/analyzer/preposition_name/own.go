package preposition_name

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func own(
	packagePath string,
	module string,
) bool {
	for _, m := range []string{module, soil.SoilModule} {
		if m != "" &&
			(packagePath == m ||
				strings.HasPrefix(
					packagePath,
					join.Empty(m, stringsConstant.Slash),
				)) {
			return true
		}
	}

	return false
}
