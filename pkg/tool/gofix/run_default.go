package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunDefault(
	o *option.Fix,
	r *output.Results,
) (w *workspace.Workspace, e error) {
	w = openWorkspace(o)
	defer func() {
		if v := recover(); v != nil {
			e = recoveredLoadFailure(v)
		}
	}()
	w.CommitHook(o.CommitHook)

	if len(o.Scopes) > 0 {
		w.Limit(
			func(path string) bool { return inScopes(o.Root, o.Scopes, path) },
		)
	}

	if o.Loaded != nil && !o.Full {
		w.Remember(loadKey(o.Root, o.Patterns), o.Loaded, o.FileSet, o.Source)
	}

	n := newRun(w, r)

	if f := n.runFix(o); f != nil {
		return w, f
	}

	n.parameterPass(o.Patterns, o.Root)
	n.aliasPass(o.Patterns, o.Root, newAliasMode(false, defaultApplies, o.Ours))
	n.formatPass(o.Patterns, o.Root)
	n.finish()

	return w, nil
}
