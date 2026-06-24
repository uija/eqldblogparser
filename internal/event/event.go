package event

import "time"

type Type string

const (
	TypeUndefined       Type = "undefined"
	TypeZoneEntered     Type = "zone_entered"
	TypeCombatHit       Type = "combat_hit"
	TypeLootItem        Type = "loot_item"
	TypeHealingReceived Type = "healing_received"
)

type Event struct {
	Type      Type
	Timestamp time.Time
	Context   Context
	Payload   map[string]any
}

func Create(t Type, pl map[string]any) Event {
	return Event{Type: t, Payload: pl}
}
func Empty() Event {
	return Create(TypeUndefined, make(map[string]any))
}
