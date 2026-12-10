package policy

import "mvdan.cc/sh/v3/syntax"

func unquotedGlob(arguments []*syntax.Word) bool {
	for _, a := range arguments {
		if globbed(a) && !plainLeading(a) {
			return true
		}
	}

	return false
}
