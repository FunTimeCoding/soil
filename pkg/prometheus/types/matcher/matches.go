package matcher

import (
	"fmt"
	"regexp"
)

func (m *Matcher) matches(value string) bool {
	r, e := regexp.Compile(fmt.Sprintf("^(?:%s)$", m.Value))

	if e != nil {
		return true
	}

	return r.MatchString(value)
}
