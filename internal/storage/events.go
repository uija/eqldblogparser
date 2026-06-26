package storage

import (
	"database/sql"
	"encoding/json"
	"maps"
	"time"

	"github.com/uija/eqldblogparser/internal/event"
)

const timestampLayout = time.RFC3339Nano

type eventInserter interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func GetLastRowTimeAndSequence(db *sql.DB, character string, server string) (time.Time, int, error) {
	var timestampValue string
	var sequence int

	err := db.QueryRow(`
		SELECT timestamp, sequence
		FROM events
		WHERE character_name = ? AND server_name = ?
		ORDER BY timestamp DESC, sequence DESC
		LIMIT 1
	`, character, server).Scan(&timestampValue, &sequence)
	if err == sql.ErrNoRows {
		return time.Time{}, 0, nil
	}
	if err != nil {
		return time.Time{}, 0, err
	}

	timestamp, err := time.Parse(timestampLayout, timestampValue)
	if err != nil {
		return time.Time{}, 0, err
	}

	return timestamp, sequence, nil
}

func InsertEvent(db eventInserter, ev event.Event) error {
	var payloadJSON any
	if len(ev.Payload) > 0 {
		data := maps.Clone(ev.Payload)
		rawJSON, err := json.Marshal(data)
		if err != nil {
			return err
		}
		payloadJSON = string(rawJSON)
	}

	_, err := db.Exec(`
		INSERT OR IGNORE INTO events (
			timestamp,
			sequence,
			type,
			character_name,
			server_name,
			level,
			zone,
			actor,
			target,
			action,
			amount,
			payload_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		ev.Timestamp.Format(timestampLayout),
		ev.Sequence,
		string(ev.Type),
		ev.Context.CharacterName,
		ev.Context.ServerName,
		ev.Context.CurrentLevel,
		ev.Context.CurrentZone,
		ev.Actor,
		ev.Target,
		ev.Action,
		ev.Amount,
		payloadJSON,
	)

	return err
}
