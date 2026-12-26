package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/receiver_plan"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/receiver_rename"
)

func renameReceiversBody(
	v *view.View,
	directory string,
	packagePath string,
	renames []*receiver_rename.Rename,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	all, set, e := package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		packagePath,
	)

	if e != nil {
		return nil, e
	}

	declaring := symbol_locator.FindPackage(all, packagePath)

	if declaring == nil {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				fmt.Sprintf("no package matches %s", packagePath),
				"",
				false,
			),
		)

		return r, nil
	}

	var planned []*receiver_plan.Plan

	for _, n := range renames {
		planned = append(planned, planReceivers(set, declaring, n, r)...)
	}

	if commit.HasUnfixed(r) {
		return r, nil
	}

	decorations := syntax_decoration.NewSet()

	for _, p := range planned {
		if f := renameReceiver(decorations, all, set, p, r); f != nil {
			return nil, f
		}
	}

	e = syntax_decoration.Restore(decorations, resolve.NewNames(all), nil, out)

	if e != nil {
		return nil, e
	}

	return r, nil
}
