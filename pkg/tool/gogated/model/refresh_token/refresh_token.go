package refresh_token

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"

type RefreshToken struct {
	stored_request.Request
	AuthenticationSession string `gorm:"index;column:authentication_session"`
}
