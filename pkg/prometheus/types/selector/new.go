package selector

import "github.com/funtimecoding/soil/pkg/prometheus/types/matcher"

func New(
	name string,
	m ...*matcher.Matcher,
) *Selector {
	return &Selector{Name: name, Matchers: m}
}
