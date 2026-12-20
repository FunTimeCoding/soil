package store

import "github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"

func (s *Store) SaveSnapshot(v *snapshot.Snapshot) error {
	return s.database.Save(v).Error
}
