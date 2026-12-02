package connection

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite/zone/connector"
	"net/url"
)

func NewForeignChecked(path string) *sql.DB {
	l := url.URL{
		Scheme:   constant.LiteFileScheme,
		Path:     path,
		RawQuery: constant.LiteForeignCheckedParameters,
	}

	return sql.OpenDB(connector.New(Driver(), l.String()))
}
