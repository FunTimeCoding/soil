package index

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (s *Snapshot) UnitKey(path string) (string, bool) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.ensure()
	u, found := s.graph.Units[path]

	if !found {
		return "", false
	}

	for _, i := range u.Imports {
		if _, workspace := s.graph.Nodes[i]; !workspace {
			continue
		}

		if _, known := s.fingerprints[i]; !known {
			return "", false
		}
	}

	sum := sha256.Sum256(
		[]byte(
			join.Space(
				unitDigest(
					s.graph,
					u,
					s.fileHash(u.Files),
					s.fingerprints,
					constant.IndexUnitKind,
				),
				s.build,
			),
		),
	)

	return hex.EncodeToString(sum[:]), true
}
