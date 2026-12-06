package source

import "go/token"

func IsGeneratedHeader(content string) bool {
	s := headerScanner([]byte(content))

	for {
		_, t, literal := s.Scan()

		if t != token.COMMENT {
			return false
		}

		if generatedComment(literal) {
			return true
		}
	}
}
