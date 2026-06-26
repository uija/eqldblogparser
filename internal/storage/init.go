package storage

import (
	"database/sql"
)

func Initialize(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp TEXT NOT NULL,
			sequence INTEGER NOT NULL DEFAULT 0,
			type TEXT NOT NULL,
			character_name TEXT NOT NULL,
			server_name TEXT NOT NULL,
			level INTEGER,
			zone TEXT,
			actor TEXT,
			target TEXT,
			action TEXT,
			amount INTEGER,
			payload_json TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(character_name, server_name, timestamp, sequence)
		);

		CREATE INDEX IF NOT EXISTS idx_events_character_server_timestamp_sequence
			ON events(character_name, server_name, timestamp, sequence);

		CREATE INDEX IF NOT EXISTS idx_events_type
			ON events(type);

		CREATE INDEX IF NOT EXISTS idx_events_actor
			ON events(actor);

		CREATE INDEX IF NOT EXISTS idx_events_target
			ON events(target);

		CREATE INDEX IF NOT EXISTS idx_events_action
			ON events(action);

		CREATE INDEX IF NOT EXISTS idx_events_zone
			ON events(zone);

		CREATE INDEX IF NOT EXISTS idx_events_level
			ON events(level);

		CREATE INDEX IF NOT EXISTS idx_events_char
		    ON events(character_name)
	`)
	return err
}
