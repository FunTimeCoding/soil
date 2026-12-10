package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/listing"
)

func Listings(v []*listing.Listing) []server.Dashboard {
	result := []server.Dashboard{}

	for _, l := range v {
		d := server.Dashboard{
			Identifier:    l.Identifier,
			Title:         l.Title,
			InGit:         l.InGit,
			InGrafana:     l.InGrafana,
			EditedOutside: l.EditedOutside,
		}

		if l.InGrafana {
			d.Version = new(l.Version)
			d.EditedBy = new(l.EditedBy)
			d.EditedAt = new(l.EditedAt)
		}

		result = append(result, d)
	}

	return result
}
