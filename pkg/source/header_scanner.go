package source

import (
	"go/scanner"
	"go/token"
)

func headerScanner(content []byte) *scanner.Scanner {
	set := token.NewFileSet()
	result := new(scanner.Scanner)
	result.Init(
		set.AddFile("", set.Base(), len(content)),
		content,
		nil,
		scanner.ScanComments,
	)

	return result
}
