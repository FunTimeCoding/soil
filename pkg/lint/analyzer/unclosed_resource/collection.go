package unclosed_resource

import "github.com/funtimecoding/soil/pkg/lint/fact"

type collection struct {
	loaded    map[string]bool
	summaries []*fact.Summary
}
