package resolver

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/pointer"
	"path"
	"strings"
)

func (r *Resolver) resolvePlugin(
	source string,
	candidate string,
) *pointer.Resolution {
	root, found := pointer.PluginRoot(source, r.Exists)

	if !found {
		return pointer.NewUnchecked(constant.ReasonPlugin)
	}

	target := path.Join(root, pointer.Normalize(candidate))

	if strings.HasPrefix(target, soil.ParentDirectory) {
		return pointer.NewConcern(constant.DeadPointerKey)
	}

	if r.Exists(target) || r.Ignored(target) {
		return pointer.NewLive(target)
	}

	return pointer.NewConcern(constant.DeadPointerKey)
}
