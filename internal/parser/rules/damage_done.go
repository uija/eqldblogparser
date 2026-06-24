package rules

import (
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/uija/eqldblogparser/internal/event"
)

//var damageDoneRex = regexp.MustCompile(`^You ([a-zA-Z ]+?) (.+) for (\d+) points? of damage\.$`)

var damageDoneRex = regexp.MustCompile(`^You ([a-zA-Z]+) (.+) for (\d+) points? of damage\.$`)

type DamageDone struct {
}

func CreateDamageDoneRule() *DamageDone {
	return &DamageDone{}
}
func (r *DamageDone) Name() string {
	return "Damage Done"
}
func (r *DamageDone) Parse(line string, ctx *event.Context) (bool, event.Event) {
	matches := damageDoneRex.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	attack := strings.TrimSpace(matches[1])
	if attack == "" || attack == "have" {
		log.Printf("Seems to be a heal. %s", line)
		return false, event.Empty()
	}
	target := strings.TrimSpace(matches[2])
	if target == "" {
		log.Printf("Has no target: %s", line)
		return false, event.Empty()
	}
	damage, err := strconv.Atoi(matches[3])
	if err != nil {
		log.Printf("Damage parsing failed. %v", err)
		return false, event.Empty()
	}
	e := event.Create(event.TypeCombatHit, map[string]any{"attack": attack, "target": target, "damage": damage})
	return true, e
}
