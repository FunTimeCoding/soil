package user_map

import "github.com/funtimecoding/soil/pkg/atlassian/opsgenie/user"

func (m *Map) User(identifier string) *user.User {
	if v, okay := m.UserMap[identifier]; okay {
		return v
	}

	return nil
}
