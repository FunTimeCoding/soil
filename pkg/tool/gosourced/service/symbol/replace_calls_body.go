package symbol

import (
	"fmt"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/call_replacement"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"go/token"
)

func (s *Service) replaceCallsBody(
	v *view.View,
	directory string,
	request *call_replacement.Request,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	refuse := func(message string) (*output.Results, error) {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, message, "", false),
		)

		return r, nil
	}

	if !token.IsIdentifier(request.Symbol) {
		return refuse(fmt.Sprintf("%s is not an identifier", request.Symbol))
	}

	if len(request.Alternatives) == 0 {
		return refuse("at least one alternative is required")
	}

	scope := request.Scope

	if len(scope) == 0 {
		scope = []string{goModConstant.AllPackages}
	}

	all, set, e := package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		scope...,
	)

	if e != nil {
		return nil, e
	}

	declaration, _, f := symbol_locator.FindDeclaration(
		all,
		request.PackagePath,
		request.Symbol,
		"",
	)

	if f != nil {
		return refuse(f.Error())
	}

	typing := extendGraph(
		v,
		directory,
		all,
		request.Alternatives,
		request.Imports,
	)
	index := packageIndex(all, typing)
	explicit, g := importQualifiers(request.Imports, index)

	if g != nil {
		return refuse(g.Error())
	}

	sites := replacedCallSites(
		all,
		set,
		declaration,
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

	if h := applyCallReplacements(set, decorations, sites, r); h != nil {
		return nil, h
	}

	if i := syntax_decoration.Restore(
		decorations,
		resolve.NewNames(all),
		nil,
		out,
	); i != nil {
		return nil, i
	}

	return r, nil
}
