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
	w.BeforeCommit(o.BeforeCommit)

	if len(o.Scopes) > 0 {
		w.Limit(
			func(path string) bool { return inScopes(o.Root, o.Scopes, path) },
		)
	}

	if o.Loaded != nil && !o.Full {
		w.Remember(loadKey(o.Root, o.Patterns), o.Loaded, o.FileSet, o.Source)
	}

	if f := runFix(o, w, r); f != nil {
		return w, f
	}

	parameterThrough(o.Patterns, o.Root, w, r)
	aliasThrough(
		o.Patterns,
		o.Root,
		newAliasMode(false, defaultApplies, o.Ours),
		w,
		r,
	)
	formatThrough(o.Patterns, o.Root, w, r)
	finish(w, r)

	return w, nil
}
