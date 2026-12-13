package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"
)

func (s *Store) Presences() ([]*presence.Presence, error) {
	var result []*presence.Presence

	return result, s.mapper.Order(constant.PresenceOrder).Find(&result).Error
}
