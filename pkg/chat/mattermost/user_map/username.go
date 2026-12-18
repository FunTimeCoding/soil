package user_map

func (m *Map) Username(alias string) string {
	return m.usernames[alias]
}
