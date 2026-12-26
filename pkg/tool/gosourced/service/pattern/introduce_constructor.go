package pattern

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func (s *Service) IntroduceConstructor(
	x context.Context,
	directory string,
	packagePath string,
	name string,
	parameters []string,
	siteParameters bool,
	assignRest bool,
	dryRun bool,
) (*output.Results, *result.Constructor, error) {
	var report *result.Constructor
	r, e := s.commit.Transact(
		x,
		directory,
		nil,
		constant.CompilingTree,
		dryRun,
		func(
			v *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			introduced, c, f := s.introduceConstructorBody(
				v,
				d,
				packagePath,
				name,
				parameters,
				siteParameters,
				assignRest,
				out,
			)
			report = c

			return introduced, f
		},
	)

	return r, report, e
}
