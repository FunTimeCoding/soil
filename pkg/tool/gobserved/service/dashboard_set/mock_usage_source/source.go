package mock_usage_source

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
	"sync"
)

type Source struct {
	mutex      sync.Mutex
	used       []*usage.Usage
	unresolved []*unresolved.Unresolved
}
