package code_scope

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"golang.org/x/tools/go/packages"
	"slices"
	"strings"
)

func File(
	p *packages.Package,
	file string,
) constant.CodeScope {
	if strings.HasSuffix(file, soil.TestSuffix) {
		return constant.ScopeTest
	}

	parts := strings.Split(innerPath(p), "/")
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
