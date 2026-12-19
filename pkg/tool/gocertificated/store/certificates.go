package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
)

func (s *Store) Certificates(
	f *certificate_filter.Filter,
) ([]record.Record, error) {
	c := f.Criteria()
	var result []record.Record
	d := s.database.Order("not_after")

	if c.Authority != nil {
		d = d.Where("issuer = ?", *c.Authority)
	}

	if c.Kind != nil {
		d = d.Where("kind = ?", *c.Kind)
	}

	if c.ExpiryCutoff != nil {
		d = d.Where("not_after < ?", *c.ExpiryCutoff)
	}

	d = revocationClause(d, c.Revoked)

	if c.Limit != nil {
		d = d.Limit(*c.Limit)
	}

	return result, d.Find(&result).Error
}
