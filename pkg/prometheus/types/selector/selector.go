package selector

import "github.com/funtimecoding/soil/pkg/prometheus/types/matcher"

type Selector struct {
	Name     string             `json:"name"`
	Matchers []*matcher.Matcher `json:"matchers"`
}
