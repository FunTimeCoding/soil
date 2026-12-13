package overview

import "github.com/funtimecoding/soil/pkg/prometheus/rule"

func New() *Overview {
	return &Overview{
		Rules:         map[string][]*rule.Rule{},
		AlertOrigin:   map[string]string{},
		SilenceOrigin: map[string]string{},
	}
}
