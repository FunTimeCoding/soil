package service

import (
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
	"strconv"
)

func groupNumber(record *search_record.Record) int {
	value, e := strconv.Atoi(
		first(record, directoryConstant.GroupNumberAttribute),
	)

	if e != nil {
		return 0
	}

	return value
}
