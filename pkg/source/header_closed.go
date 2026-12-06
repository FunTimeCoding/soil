package source

import "go/token"

func headerClosed(content []byte) bool {
	s := headerScanner(content)

	for {
		_, t, _ := s.Scan()

		if t != token.COMMENT {
			return t != token.EOF
		}
	}
}
