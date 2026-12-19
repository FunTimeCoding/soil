package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/client"

func (s *Store) ListClients() ([]*client.Client, error) {
	var result []*client.Client

	return result, s.mapper.Order("create_time desc").Find(&result).Error
}
