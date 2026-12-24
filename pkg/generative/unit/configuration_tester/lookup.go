package configuration_tester

import "github.com/funtimecoding/soil/pkg/generative/constant"

func Lookup(name string) (string, bool) {
	if name == constant.FixtureExpansionName {
		return constant.FixtureExpansionValue, true
	}

	return "", false
}
