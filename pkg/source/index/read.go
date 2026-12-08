package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/record"
)

func (s *Snapshot) read(
	path string,
	key string,
) bool {
	v, okay := s.fetch(
		constant.IndexPackageKind,
		path,
		key,
		record.NewPackage(""),
	)

	if !okay {
		return false
	}

	s.fingerprints[path] = v.(*record.Package).Fingerprint
	complete := true

	for _, k := range s.kinds {
		if _, known := s.facts[k.Name][path]; known {
			continue
		}

		value, found := s.fetch(
			s.kindStore(constant.IndexFactsKind, k),
			path,
			s.kindKey(key, k),
			k.Value(),
		)

		if found {
			s.facts[k.Name][path] = value

			continue
		}

		complete = false
	}

	return complete
}
