package dump_program

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"strconv"
)

func connectArguments(
	i *postgres_instance.Instance,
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
