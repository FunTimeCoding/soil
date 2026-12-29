package service

import (
	"github.com/funtimecoding/soil/pkg/gw2/combat_log"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/response"
	"path/filepath"
)

func zippedLogs(logs []*response.Log) []*response.Log {
	var result []*response.Log

	for _, l := range logs {
		if combat_log.Zipped(filepath.Base(l.FileName)) {
			result = append(result, l)
		}
	}

	return result
}
