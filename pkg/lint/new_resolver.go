package lint

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/pointer"
	"github.com/funtimecoding/soil/pkg/lint/pointer/resolver"
	"github.com/funtimecoding/soil/pkg/lint/repository"
)

func newResolver(
	x context.Context,
	p *repository.Repository,
	o *option.Lint,
) *resolver.Resolver {
	r := resolver.New()
	r.Roots = pointer.Roots(p.Paths)
	r.ImplicitBases = p.ImplicitBases
	r.Registries = o.Registries
	r.Exists = p.Exists
	r.SiblingExists = p.SiblingExists
	r.Ignored = p.Ignored
	r.Stdlib = stdlibMatcher(x)
	r.Dependency = dependencyMatcher(p.Modules)
	r.PrefixExists = p.PrefixExists
	r.Literal = p.Literal
	r.Routes = p.Routes
	r.Headings = p.Headings
	r.Declares = p.Declares
	r.DeclaresType = p.DeclaresType
	r.Tests = p.Tests
	r.TestElsewhere = p.TestElsewhere

	return r
}
