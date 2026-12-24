package store_tester

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{t: t}

	for _, f := range o {
		f(result)
	}

	var d *sql.DB

	if result.path == "" {
		d = connection.NewMemory()
	} else {
		d = connection.New(logger.New(t.Context()), result.path)
	}

	t.Cleanup(func() { errors.PanicClose(d) })
	migrate.AutoMigrate(t.Context(), d)
	result.Store = store.New(d, generativeConstant.OllamaEmbedModel)

	if result.searchFixture {
		result.indexSearchFixture()
	}

	if result.taggedFixture {
		result.tagFixture()
	}

	return result
}
