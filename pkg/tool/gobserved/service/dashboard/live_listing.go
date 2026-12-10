package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/listing"
)

func (s *Service) liveListing(
	x context.Context,
	identifier string,
	account string,
) (*listing.Listing, error) {
	d, e := s.live(x, identifier)

	if e != nil {
		return nil, e
	}

	result := listing.New(d.Identifier, d.Title)
	result.InGit = s.find(identifier) != nil
	result.InGrafana = true
	result.Version = d.Version
	result.EditedBy = d.EditedBy
	result.EditedAt = d.EditedAt
	result.EditedOutside = d.EditedBy != account

	return result, nil
}
