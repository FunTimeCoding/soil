package user_detail_fake

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (f *Fake) UserDetail(
	_ context.Context,
	token string,
) (*signed_user.User, error) {
	f.Asked = append(f.Asked, token)

	if f.Failure != nil {
		return nil, f.Failure
	}

	return f.User, nil
}
