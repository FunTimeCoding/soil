package gocheck

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	resolveOption "github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	goanalyzeConstant "github.com/funtimecoding/soil/pkg/tool/goanalyze/constant"
	goanalyzeOption "github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func goanalyzeStage(
	o *option.Check,
	patterns []string,
	shown []string,
	reported map[string]bool,
	snapshot *index.Snapshot,
	w *workspace.Workspace,
) *output.Results {
	header := lint.HeaderLine(
		goanalyzeConstant.Identity.Name(),
		o.Root,
		lint.PatternDetail(shown),
	)
	a := goanalyzeOption.New()
	a.Root = o.Root
	a.Patterns = patterns
	a.Index = o.Index
	a.Comment = commentSetting(o)
	overlay := w.Layer().Overlay()
	loaded, source, okay := gofix.RememberedLoad(w, o.Root, patterns)

	if !okay {
		l := resolveOption.New(o.Root, snapshot.Graph().Tags)
		l.Overlay = overlay
		l.Source = load_source.New(overlay)
		raw, _, e := resolve.Load(l, patterns...)
		errors.PanicOnError(e)

		if failures := loadFailures(o.Root, raw); len(failures.Entries) > 0 {
			failures.Header = header

			return failures
		}

		loaded = raw
		source = l.Source
	}

	r := goanalyze.AnalyzeLoaded(a, loaded, source, reported, snapshot)
	r.Header = header

	if !o.Fix {
		translate(r, o.Root, w.Layer().Changes())
	}

	return r
}
