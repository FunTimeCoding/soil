package face

import "github.com/funtimecoding/soil/pkg/lint/fact"

type Set struct {
	methodInterfaces map[string][]*fact.Interface
	known            map[string]bool
	loaded           map[string]bool
}
