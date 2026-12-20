package dump_program

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/instance"
	"strconv"
)

func connectArguments(
	i *instance.Instance,
	database string,
) []string {
	return []string{
		"--host",
		i.Host,
		"--port",
		strconv.Itoa(i.Port),
		"--username",
		i.User,
		"--dbname",
		database,
		"--no-password",
	}
}
