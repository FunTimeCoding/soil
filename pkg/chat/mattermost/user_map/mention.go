package user_map

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
)

func (m *Map) Mention(username string) string {
	user := m.User(user_query.New().Name(username))

	if user == nil {
		return ""
	}

	return fmt.Sprintf("@%s", user.Username)
}
