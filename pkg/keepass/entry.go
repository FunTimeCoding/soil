package keepass

import (
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
	"github.com/tobischo/gokeepasslib/v3"
)

func (c *Client) Entry(
	q *entry_query.Query,
) (*gokeepasslib.Entry, *gokeepasslib.Group, error) {
	s := q.Criteria()

	if s.Criterion == constant.EntryCriterionUnset {
		return nil, nil, validation.New(constant.EntryQueryUnset)
	}

	var entries []*gokeepasslib.Entry
	var groups []*gokeepasslib.Group
	c.Walk(
		func(
			_ string,
			group *gokeepasslib.Group,
			entry *gokeepasslib.Entry,
		) {
			if matchesEntry(s, entry) {
				entries = append(entries, entry)
				groups = append(groups, group)
			}
		},
	)

	switch len(entries) {
	case 0:
		return nil, nil, nil
	case 1:
		return entries[0], groups[0], nil
	default:
		return nil, nil, ambiguous.Format(constant.EntryAmbiguous, s.Title)
	}
}
