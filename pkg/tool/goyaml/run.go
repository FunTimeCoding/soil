package goyaml

import "strings"

func Run(paths []string) []string {
	var result []string

	for _, path := range paths {
		if e := Check(path); e != nil {
			result = append(
				result,
				strings.Join([]string{path, e.Error()}, ": "),
			)
		}
	}

	return result
}
