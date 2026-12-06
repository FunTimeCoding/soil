package actor

import "github.com/funtimecoding/soil/pkg/web/constant"

func NewSession(name string) *Actor {
	return New(constant.ActorKindSession, name)
}
