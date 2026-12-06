package actor

import "github.com/funtimecoding/soil/pkg/web/constant"

func NewUser(subject string) *Actor {
	return New(constant.ActorKindUser, subject)
}
