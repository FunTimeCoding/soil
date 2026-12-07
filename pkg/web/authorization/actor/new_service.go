package actor

import "github.com/funtimecoding/soil/pkg/web/constant"

func NewService(name string) *Actor {
	return New(constant.ActorKindService, name)
}
