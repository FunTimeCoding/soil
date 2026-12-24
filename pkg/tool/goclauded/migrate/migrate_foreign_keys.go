package migrate

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"gorm.io/gorm"
)

func migrateForeignKeys(d *gorm.DB) {
	addForeignKeys(
		d,
		"event",
		`CREATE TABLE event_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			kind TEXT,
			actor TEXT,
			create_time DATETIME
		)`,
		"identifier, session_identifier, kind, actor, create_time",
	)
	addForeignKeys(
		d,
		constant.CompletionTable,
		`CREATE TABLE completion_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			name TEXT,
			kind TEXT,
			topic TEXT,
			summary TEXT,
			create_time DATETIME,
			sequence INTEGER,
			complete_time DATETIME
		)`,
		"identifier, session_identifier, name, kind, topic, summary, create_time, sequence, complete_time",
	)
	addForeignKeys(
		d,
		constant.SummaryTable,
		`CREATE TABLE summary_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			name TEXT,
			body TEXT,
			create_time DATETIME
		)`,
		"identifier, session_identifier, name, body, create_time",
	)
	addForeignKeys(
		d,
		constant.Label,
		`CREATE TABLE label_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			key TEXT,
			value TEXT
		)`,
		"identifier, session_identifier, key, value",
	)
	d.Exec(
		"CREATE UNIQUE INDEX IF NOT EXISTS session_key_value ON label (session_identifier, key, value)",
	)
	addForeignKeys(
		d,
		constant.Pulse,
		`CREATE TABLE pulse_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			from_name TEXT,
			body TEXT,
			consumed NUMERIC,
			create_time DATETIME
		)`,
		"identifier, session_identifier, from_name, body, consumed, create_time",
	)
	addForeignKeys(
		d,
		constant.ContextLoadTable,
		`CREATE TABLE context_load_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			call_identifier TEXT,
			reference TEXT,
			kind TEXT,
			name TEXT,
			tier TEXT,
			query TEXT,
			load_time DATETIME,
			UNIQUE (session_identifier, call_identifier, reference)
		)`,
		"identifier, session_identifier, call_identifier, reference, kind, name, tier, query, load_time",
	)
	addForeignKeys(
		d,
		constant.ToolCallTable,
		`CREATE TABLE tool_call_new (
			identifier INTEGER PRIMARY KEY AUTOINCREMENT,
			session_identifier TEXT NOT NULL
				REFERENCES session(identifier) ON DELETE CASCADE,
			call_identifier TEXT,
			tool TEXT,
			input TEXT,
			failed NUMERIC,
			call_time DATETIME,
			UNIQUE (session_identifier, call_identifier)
		)`,
		"identifier, session_identifier, call_identifier, tool, input, failed, call_time",
	)
}
