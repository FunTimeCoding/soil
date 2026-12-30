package constant

import "github.com/funtimecoding/soil/pkg/lint/types/restriction"

var RestrictedCalls = []restriction.Restriction{
	{
		Package: "database/sql",
		Symbol:  "Open",
		AllowedPackages: []string{
			"github.com/funtimecoding/soil/pkg/relational",
			"github.com/funtimecoding/soil/pkg/relational/lite/connection",
		},
		Message: "open raw sqlite through relational/lite/connection.New and postgres through relational (see doc/ai/spec/database.md)",
	},
	{
		Package: "database/sql",
		Symbol:  "OpenDB",
		AllowedPackages: []string{
			"github.com/funtimecoding/soil/pkg/relational",
			"github.com/funtimecoding/soil/pkg/relational/lite",
			"github.com/funtimecoding/soil/pkg/relational/lite/connection",
		},
		Message: "open raw sqlite through relational/lite/connection.New and postgres through relational (see doc/ai/spec/database.md)",
	},
	{
		Package: "gorm.io/gorm",
		Symbol:  "Open",
		AllowedPackages: []string{
			"github.com/funtimecoding/soil/pkg/relational",
			"github.com/funtimecoding/soil/pkg/relational/lite",
		},
		Message: "open databases through relational.Open, relational.NewMapper, lite.New, or lite.NewMemory (see doc/ai/spec/database.md)",
	},
	{Package: HTTPPackage, Symbol: "Get", Message: OwnedClientMessage},
	{Package: HTTPPackage, Symbol: "Post", Message: OwnedClientMessage},
	{Package: HTTPPackage, Symbol: "Head", Message: OwnedClientMessage},
	{Package: HTTPPackage, Symbol: "PostForm", Message: OwnedClientMessage},
	{
		Package: HTTPPackage,
		Symbol:  "DefaultClient",
		Message: OwnedClientMessage,
	},
	{
		Package: HTTPPackage,
		Symbol:  "DefaultTransport",
		Message: OwnedClientMessage,
	},
	{
		Package:         FormPackage,
		Symbol:          "Redirect",
		AllowedPackages: []string{ViewPackage, WebUnitPackage},
		Message:         FormAnswerMessage,
	},
	{
		Package:         FormPackage,
		Symbol:          "IdentifierRedirect",
		AllowedPackages: []string{ViewPackage, WebUnitPackage},
		Message:         FormAnswerMessage,
	},
	{
		Package:         GormPackage,
		Receiver:        GormDatabase,
		Symbol:          "Transaction",
		AllowedPackages: []string{RelationalPackage, ManualTransactionPackage},
		Message:         TransactionMessage,
	},
	{
		Package:         GormPackage,
		Receiver:        GormDatabase,
		Symbol:          "Begin",
		AllowedPackages: []string{RelationalPackage, ManualTransactionPackage},
		Message:         TransactionMessage,
	},
	{
		Package:         GormPackage,
		Receiver:        GormDatabase,
		Symbol:          "Commit",
		AllowedPackages: []string{RelationalPackage, ManualTransactionPackage},
		Message:         TransactionMessage,
	},
	{
		Package:         GormPackage,
		Receiver:        GormDatabase,
		Symbol:          "Rollback",
		AllowedPackages: []string{RelationalPackage, ManualTransactionPackage},
		Message:         TransactionMessage,
	},
}
