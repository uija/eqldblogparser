package parser

import (
	"strings"

	"github.com/uija/eqldblogparser/internal/event"
	"github.com/uija/eqldblogparser/internal/parser/rules"
)

func prepareRules(parser *Parser) {

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeZoneEntered, `^You have entered (.+)\.$`,
	).AddField(
		1, "action", "string",
	).AddContextFunc(
		func(ctx *event.Context, e *event.Event) {
			if e.Action != "" {
				ctx.CurrentZone = e.Action
			}
		},
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeHealReceived, `^You have been healed for (\d+) points? of damage\.$`,
	).AddField(
		1, "amount", "int",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypePlayerCombatHit, `^You ([a-zA-Z]+) (.+) for (\d+) points? of damage\.$`,
	).AddValidatedField(
		1, "action", "string", func(value string) bool { return !strings.EqualFold(value, "have") },
	).AddField(
		2, "target", "string",
	).AddField(
		3, "amount", "int",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypePlayerCombatMiss, `^You try to ([A-Za-z]+) (.+?), but miss!$`,
	).AddField(
		1, "attack", "string",
	).AddField(
		2, "target", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypePlayerCombatAvoided, `^You try to ([A-Za-z]+) (.+?), but (.+?) (dodges|parries|blocks|ripostes)!$`,
	).AddField(
		1, "attack", "string",
	).AddField(
		2, "target", "string",
	).AddField(
		4, "action", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypePlayerCombatAbsorbed, `^You try to ([A-Za-z]+) (.+?), but (.+?)'s magical skin absorbs the blow!$`,
	).AddField(
		1, "attack", "string",
	).AddField(
		2, "target", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypePlayerCombatInvulnerable, `^You try to ([A-Za-z]+) (.+?), but (.+?) is INVULNERABLE!$`,
	).AddField(
		1, "attack", "string",
	).AddField(
		2, "target", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeIncomingCombatHit, `^(.+?) ([A-Za-z]+s) YOU for (\d+) points? of damage\.$`,
	).AddField(
		1, "actor", "string",
	).AddField(
		2, "action", "string",
	).AddField(
		3, "amount", "int",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeIncomingCombatMiss, `^(.+?) tries to ([A-Za-z]+) YOU, but misses!$`,
	).AddField(
		1, "actor", "string",
	).AddField(
		2, "attack", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeIncomingCombatAvoided, `^(.+?) tries to ([A-Za-z]+) YOU, but YOU (dodge|parry|block|riposte)!$`,
	).AddField(
		1, "actor", "string",
	).AddField(
		2, "attack", "string",
	).AddField(
		3, "action", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeIncomingCombatAbsorbed, `^(.+?) tries to ([A-Za-z]+) YOU, but YOUR magical skin absorbs the blow!$`,
	).AddField(
		1, "actor", "string",
	).AddField(
		2, "action", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeNonMeleeDamage, `^(.+?) hit (.+?)\s+for (\d+) points? of non-melee damage\. \((.+)\)$`,
	).AddField(
		1, "actor", "string",
	).AddField(
		2, "target", "string",
	).AddField(
		3, "amount", "int",
	).AddField(
		4, "action", "string",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeKillSelf, `^You have slain (.+)!$`,
	).AddField(
		1, "target", "string",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeDeath, `^You have been slain by (.+)!$`,
	).AddField(
		1, "actor", "string",
	))

	// TODO: Looting items. Dunno if the THJ one looks correct. (Autoloot)
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeLootCoin, `^You receive (.+) from the corpse\.$`,
	).AddField(
		1, "amount", "money",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeVendorSale, `^You receive (.+) from (.+?) for the (.+)\(s\)\.$`,
	).AddField(
		1, "amount", "money",
	).AddField(
		2, "actor", "string",
	).AddField(
		3, "action", "string",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeLevelUp, `^You have gained a level! Welcome to level (\d+)!$`,
	).AddField(
		1, "amount", "int",
	).AddContextFunc(func(ctx *event.Context, e *event.Event) {
		ctx.CurrentLevel = int(e.Amount)
	}))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSkillUp, `^You have become better at (.+)! \((\d+)/(\d+)\)$`,
	).AddField(
		1, "action", "string",
	).AddField(
		2, "amount", "int",
	).AddField(
		3, "maxvalue", "int",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellCast, `^You begin casting (.+)\.$`,
	).AddField(
		1, "action", "string",
	).AddContextFunc(func(ctx *event.Context, e *event.Event) {
		ctx.LastCastSpell = e.Action
	}))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellResistSelf, `^You resist the (.+) spell!$`,
	).AddField(
		1, "action", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellResistTarget, `^Your target resisted the (.+) spell\.$`,
	).AddField(
		1, "action", "string",
	))
	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellDidNotTakeHold, `^Your spell did not take hold\.$`,
	).AddLastCastSpell())

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellAbsorbedIncoming, `^(.+?) tries to cast on YOU, but YOUR magical skin absorbs the spell\.$`,
	).AddField(
		1, "actor", "string",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeSpellFizzleSelf, `^Your spell fizzles!$`,
	).AddLastCastSpell())

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeFactionChange, `^Your faction standing with (.+) has been adjusted by (-?\d+)\.$`,
	).AddField(
		1, "action", "string",
	).AddField(
		2, "amount", "int",
	))

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeAAPointGain, `^You have gained an ability point!\s+You now have (\d+) ability points?\.$`,
	).AddField(
		1, "amount", "int",
	))

	parser.Rules = append(parser.Rules, rules.CreateCriticalHitRule())

	parser.Rules = append(parser.Rules, rules.CreateBasicRegexpRule(
		event.TypeBowShotDamageMultiplier, `^Your bow shot did (double|triple) dmg\.$`,
	).AddField(1, "action", "string"))

}
