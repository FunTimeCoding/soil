package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
	"gorm.io/gorm"
)

func renameMessageColumns(d *gorm.DB) {
	schema.RenameColumns(
		d,
		message.Stub(),
		map[string]string{
			constant.OldSenderColumn:    constant.SenderColumn,
			constant.OldRecipientColumn: constant.RecipientColumn,
		},
	)
}
