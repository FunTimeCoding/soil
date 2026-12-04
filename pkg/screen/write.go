package screen

import (
	"github.com/funtimecoding/soil/pkg/screen/constant"
	"unicode/utf8"
)

func (s *Screen) Write(p []byte) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	b := append(s.pending, p...)
	i := 0

	for i < len(b) {
		if b[i] == constant.Escape {
			n := s.sequence(b[i:])

			if n == 0 {
				break
			}

			i += n

			continue
		}

		if !utf8.FullRune(b[i:]) {
			break
		}

		r, size := utf8.DecodeRune(b[i:])
		s.character(r)
		i += size
	}

	s.pending = append([]byte(nil), b[i:]...)
	s.changed.Broadcast()

	return len(p), nil
}
