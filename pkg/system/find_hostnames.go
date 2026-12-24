package system

import (
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"net"
	"strings"
)

func FindHostnames(host string) ([]string, error) {
	var result []string
	clean, cleanFail := CleanAddress(host)

	if cleanFail != nil {
		return result, cleanFail
	}

	host = clean

	if net.ParseIP(host) != nil {
		names, lookupFail := net.LookupAddr(host)

		if lookupFail != nil {
			if strings.HasSuffix(
				lookupFail.Error(),
				"nodename nor servname provided, or not known",
			) {
				return result, nil
			}

			return result, fmt.Errorf("lookup: %w", lookupFail)
		}

		result = names

		for i := range result {
			result[i] = strings.TrimSuffix(result[i], soil.CurrentDirectory)
		}
	} else {
		result = []string{host}
	}

	return result, nil
}
