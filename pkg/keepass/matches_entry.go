package keepass

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
	"github.com/tobischo/gokeepasslib/v3"
)

func matchesEntry(
	s *entry_query.Selection,
	entry *gokeepasslib.Entry,
) bool {
	if s.Criterion == constant.EntryIdentifierCriterion {
		return fmt.Sprintf("%x", entry.UUID) == s.Identifier
	}

	if entry.GetTitle() != s.Title {
		return false
	}

	if s.User == "" {
		return true
	}

	v := entry.Get(constant.UserNameKey)

	return v != nil && v.Value.Content == s.User
}
