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
			created_at DATETIME
		)`,
		"identifier, session_identifier, kind, actor, created_at",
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
			created_at DATETIME,
			sequence INTEGER,
			completed_at DATETIME
		)`,
		"identifier, session_identifier, name, kind, topic, summary, created_at, sequence, completed_at",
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
			created_at DATETIME
		)`,
		"identifier, session_identifier, name, body, created_at",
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
			created_at DATETIME
		)`,
		"identifier, session_identifier, from_name, body, consumed, created_at",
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
			occurred_at DATETIME,
			UNIQUE (session_identifier, call_identifier, reference)
		)`,
		"identifier, session_identifier, call_identifier, reference, kind, name, tier, query, occurred_at",
	)
}
