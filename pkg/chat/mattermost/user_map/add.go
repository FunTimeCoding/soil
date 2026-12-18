package user_map

import "github.com/mattermost/mattermost/server/public/model"

func (m *Map) Add(u *model.User) *model.User {
	if _, okay := m.users[u.Id]; !okay {
		m.users[u.Id] = u
	}

	if _, okay := m.identifiers[u.Username]; !okay {
		m.identifiers[u.Username] = u.Id
	}

	if m.userAlias != nil {
		if alias := m.userAlias(u.Username); alias != "" {
			if _, okay := m.usernames[alias]; !okay {
				m.usernames[alias] = u.Username
			}
		}
	}

	return u
}
