package rules

import (
	"log"
	"regexp"
	"strconv"

	"github.com/uija/eqldblogparser/internal/event"
)

var healingReceivedRex = regexp.MustCompile(`^You have been healed for (\d+) points? of damage\.$`)

type HealingReceived struct {
}

func CreateHealingReceivedRule() *HealingReceived {
	return &HealingReceived{}
}
func (r *HealingReceived) Name() string {
	return "Healing Received"
}
func (r *HealingReceived) Parse(line string, ctx *event.Context) (bool, event.Event) {
	matches := healingReceivedRex.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	damage, err := strconv.Atoi(matches[1])
	if err != nil {
		log.Printf("Damage parsing failed. %v", err)
		return false, event.Empty()
	}
	e := event.Create(event.TypeHealingReceived, map[string]any{"damage": damage})
	return true, e
}
