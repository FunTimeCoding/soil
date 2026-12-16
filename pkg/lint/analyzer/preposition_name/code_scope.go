package preposition_name

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"slices"
	"strings"
)

func codeScope(
	packagePath string,
	file string,
) constant.CodeScope {
	if strings.HasSuffix(file, soil.TestSuffix) {
		return constant.ScopeTest
	}

	parts := strings.Split(packagePath, "/")
	name := parts[len(parts)-1]

	if strings.HasPrefix(name, constant.MockPrefix) {
		return constant.ScopeMock
	}

	if slices.Contains(parts, constant.ExampleDirectory) {
		return constant.ScopeExample
	}

	if strings.HasSuffix(name, constant.TesterSuffix) ||
		slices.Contains(parts, constant.UnitDirectory) ||
		slices.Contains(parts, constant.IntegrationDirectory) {
		return constant.ScopeSupport
	}

	return constant.ScopeProduction
}
