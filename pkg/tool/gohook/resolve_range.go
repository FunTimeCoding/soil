package gohook

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/changed"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohook/option"
)

func ResolveRange(
	x context.Context,
	root string,
	o *option.Run,
) *changed.Range {
	switch {
	case o.Base != "":
		return changed.New(o.Base, o.Head)
	case o.Hook == gitConstant.HookPrePush && o.Input != "":
		return changed.NewPushReferences(x, root, o.Input)
	default:
		return changed.NewHook(x, root, o.Hook)
	}
}
