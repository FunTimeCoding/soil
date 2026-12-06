package user

import "github.com/funtimecoding/soil/pkg/web/constant"

func (u *User) TableName() string {
	return constant.KnownUserTable
}
