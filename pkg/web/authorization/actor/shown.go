package actor

import "github.com/funtimecoding/soil/pkg/web/constant"

func (a *Actor) Shown(names map[string]string) string {
	if a.Kind != constant.ActorKindUser {
		return a.Identifier
	}

	if name := names[a.Identifier]; name != "" {
		return name
	}

	return a.Identifier
}
