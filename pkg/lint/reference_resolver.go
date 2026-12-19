package lint

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/pointer/resolver"
)

func ReferenceResolver(x context.Context, root string) *resolver.Resolver {
	o := option.New("", false)
	o.Metadata = true
	repository, _ := Walk(root, o)

	return newResolver(x, repository, o)
}
