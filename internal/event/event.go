package event

import "time"

type Type string

const (
	TypeUndefined                Type = "undefined"
	TypeZoneEntered              Type = "zone_entered"
	TypePlayerCombatHit          Type = "player_combat_hit"
	TypePlayerCombatMiss         Type = "player_combat_miss"
	TypePlayerCombatAvoided      Type = "player_combat_avoided"
	TypePlayerCombatAbsorbed     Type = "player_combat_absorbed"
	TypePlayerCombatInvulnerable Type = "player_combat_invulnerable"
	TypeCriticalHit              Type = "critical_hit"
	TypeBowShotDamageMultiplier  Type = "bow_shot_damage_multiplier"
	TypeIncomingCombatHit        Type = "incoming_combat_hit"
	TypeIncomingCombatMiss       Type = "incoming_combat_miss"
	TypeIncomingCombatAvoided    Type = "incoming_combat_avoided"
	TypeIncomingCombatAbsorbed   Type = "incoming_combat_absorbed"
	TypeCompanionCombatHit       Type = "companion_combat_hit"
	TypeNonMeleeDamage           Type = "non_melee_damage"
	TypeKillSelf                 Type = "kill_self"
	TypeKillObserved             Type = "kill_observed"
	TypeDeath                    Type = "death"
	TypeKnockedUnconscious       Type = "knocked_unconscious"
	TypeLootItem                 Type = "loot_item"
	TypeLootCoin                 Type = "loot_coin"
	TypeVendorSale               Type = "vendor_sale"
	TypeXPGain                   Type = "xp_gain"
	TypeAAPointGain              Type = "aa_point_gain"
	TypeLevelUp                  Type = "level_up"
	TypeSkillUp                  Type = "skill_up"
	TypeSpellCast                Type = "spell_cast"
	TypeSpellResistSelf          Type = "spell_resist_self"
	TypeSpellResistTarget        Type = "spell_resist_target"
	TypeSpellDidNotTakeHold      Type = "spell_did_not_take_hold"
	TypeSpellAbsorbedIncoming    Type = "spell_absorbed_incoming"
	TypeSpellFizzleSelf          Type = "spell_fizzle_self"
	TypeSpellFizzleObserved      Type = "spell_fizzle_observed"
	TypeHealObserved             Type = "heal_observed"
	TypeHealReceived             Type = "heal_received"
	TypeAbsorbShield             Type = "absorb_shield"
	TypeFactionChange            Type = "faction_change"
	TypeTargetChanged            Type = "target_changed"
)

type Event struct {
	Type      Type
	Timestamp time.Time
	Sequence  int
	Context   Context

	Actor  string
	Target string
	Action string
	Amount int64

	Payload map[string]any
}

func Create(t Type, pl map[string]any) Event {
	return Event{Type: t, Payload: pl, Sequence: 0}
}
func Empty() Event {
	return Create(TypeUndefined, make(map[string]any))
}
