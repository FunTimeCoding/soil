package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.instances.Register(s.server)
	s.server.AddTool(
		mcp.NewTool(
			constant.Query,
			mcp.WithDescription(
				"Run SQL against the active store, writes included, with foreign keys enforced. Every statement runs and the last one's rows answer, at most 1000 with truncated set when more existed; changed counts the rows the call inserted, updated or deleted. A transaction left open at the end of the call is rolled back and rolled_back says so, so BEGIN and COMMIT belong in one call. A started query runs to its end even if the call is abandoned. Take a backup first when a write matters",
			),
			mcp.WithString(
				constant.SqlParameter,
				mcp.Required(),
				mcp.Description("SQL to run"),
			),
		),
		mcp.NewTypedToolHandler(s.query),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Explain,
			mcp.WithDescription(
				"Show the query plan for a statement (EXPLAIN QUERY PLAN); runs read-only, so a statement that would write is refused",
			),
			mcp.WithString(
				constant.SqlParameter,
				mcp.Required(),
				mcp.Description("SQL to explain"),
			),
		),
		mcp.NewTypedToolHandler(s.explain),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListTables,
			mcp.WithDescription("List tables and views in the active store"),
		),
		mcp.NewTypedToolHandler(s.listTables),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DescribeTable,
			mcp.WithDescription(
				"Show columns, types, nullability, defaults and primary key positions for a table",
			),
			mcp.WithString(
				constant.TableParameter,
				mcp.Required(),
				mcp.Description("Table name"),
			),
		),
		mcp.NewTypedToolHandler(s.describeTable),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListIndexes,
			mcp.WithDescription(
				"List indexes on a table, with uniqueness, origin and definition",
			),
			mcp.WithString(
				constant.TableParameter,
				mcp.Required(),
				mcp.Description("Table name"),
			),
		),
		mcp.NewTypedToolHandler(s.listIndexes),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CreateBackup,
			mcp.WithDescription(
				"Back up the active store with VACUUM INTO while its owner keeps running: a consistent, compacted snapshot, checked with integrity_check and written with a sha256 beside it",
			),
		),
		mcp.NewTypedToolHandler(s.createBackup),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListBackups,
			mcp.WithDescription(
				"List the active store's backups, newest first",
			),
		),
		mcp.NewTypedToolHandler(s.listBackups),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.RestoreBackup,
			mcp.WithDescription(
				"Restore a backup over the active store. Refused while any process holds the store open - the refusal names each by pid and command; ask the user, or stop the owning daemon only when you know what that interrupts, then call again. gosqlited never stops or starts a daemon",
			),
			mcp.WithString(
				constant.BackupParameter,
				mcp.Required(),
				mcp.Description("Backup name, as list_backups shows it"),
			),
		),
		mcp.NewTypedToolHandler(s.restoreBackup),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DeleteBackup,
			mcp.WithDescription("Delete a backup of the active store"),
			mcp.WithString(
				constant.BackupParameter,
				mcp.Required(),
				mcp.Description("Backup name, as list_backups shows it"),
			),
		),
		mcp.NewTypedToolHandler(s.deleteBackup),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.TableSizes,
			mcp.WithDescription(
				"Show row counts and bytes per table, its indexes included, largest first; counts every row, so a large store takes a moment",
			),
		),
		mcp.NewTypedToolHandler(s.tableSizes),
	)
}
