package index

import (
	"crypto/sha256"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (s *Snapshot) factDigest(
	kind string,
	path string,
	v any,
) []byte {
	cached, found := s.digests[kind]

	if !found {
		cached = make(map[string][]byte)
		s.digests[kind] = cached
	}

	if d, known := cached[path]; known {
		return d
	}

	sum := sha256.Sum256(notation.Marshal(v))
	cached[path] = sum[:]

	return sum[:]
}
