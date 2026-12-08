package load_source

import (
	"bytes"
	"os"
)

func (s *Source) Read(path string) ([]byte, error) {
	if content, found := s.Parsed(path); found {
		return bytes.Clone(content), nil
	}

	if content, found := s.overlay[path]; found {
		return bytes.Clone(content), nil
	}

	return os.ReadFile(path)
}
