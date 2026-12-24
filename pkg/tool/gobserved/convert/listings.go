package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/listing"
)

func Listings(v []*listing.Listing) []server.Dashboard {
	result := []server.Dashboard{}

	for _, l := range v {
		d := server.Dashboard{
			Identifier: l.Identifier,
			Title:      l.Title,
			InGit:      l.InGit,
			InGrafana:  l.InGrafana,
			Drifted:    l.Drifted,
		}

		if l.InGrafana {
			d.Version = new(l.Version)
			d.EditedBy = new(l.Editor)
			d.EditTime = new(l.EditTime)
		}

		result = append(result, d)
	}

	return result
}
