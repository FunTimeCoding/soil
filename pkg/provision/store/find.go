package store

import (
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/relational"
)

func (s *Store) Find(identifier uint) (*run.Run, error) {
	var result run.Run

	if e := relational.FetchOne(
		s.mapper.Table(s.tableName).Where("id = ?", identifier),
		&result,
		"run",
		identifier,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
