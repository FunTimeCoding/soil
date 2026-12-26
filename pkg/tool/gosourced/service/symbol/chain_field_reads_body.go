package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"go/token"
)

func (s *Service) chainFieldReadsBody(
	v *view.View,
	directory string,
	request *field_chain.Request,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	refuse := func(message string) (*output.Results, error) {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, message, "", false),
		)

		return r, nil
	}

	for _, name := range []string{request.Type, request.Field, request.Method} {
		if !token.IsIdentifier(name) {
			return refuse(fmt.Sprintf("%s is not an identifier", name))
		}
	}

	all, set, e := v.DependentPackages(directory, request.PackagePath)

	if e != nil {
		return nil, e
	}

	typing := extendGraph(v, directory, all, request.Arguments, request.Imports)
	index := packageIndex(all, typing)
	explicit, f := importQualifiers(request.Imports, index)

	if f != nil {
		return refuse(f.Error())
	}

	field, signature, f := chainedField(all, request)

	if f != nil {
		return refuse(f.Error())
	}

	sites := fieldReadSites(
		all,
		set,
		field,
		signature,
		request,
		symbol_locator.PackageNames(typing),
		explicit,
		index,
		r,
	)

	if commit.HasUnfixed(r) {
		return r, nil
	}

	decorations := syntax_decoration.NewSet()
	e = applyFieldChains(set, decorations, sites, request, r)

	if e != nil {
		return nil, e
	}

	e = syntax_decoration.Restore(decorations, resolve.NewNames(all), nil, out)

	if e != nil {
		return nil, e
	}

	return r, nil
}
