package actor

import "github.com/funtimecoding/soil/pkg/web/constant"

func NewNone() *Actor {
	return New(constant.ActorKindNone, "")
}
