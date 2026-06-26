package rules

import (
	"regexp"
	"strconv"

	"github.com/uija/eqldblogparser/internal/event"
)

type CriticalHitRule struct{}

var criticalHitRuleRegExp = regexp.MustCompile(`^(.+?) scores a critical hit! \((\d+)\)$`)

func CreateCriticalHitRule() *CriticalHitRule {
	return &CriticalHitRule{}
}

func (r *CriticalHitRule) Name() string {
	return string(event.TypeCriticalHit)
}
func (r *CriticalHitRule) Parse(line string, ctx *event.Context) (bool, event.Event) {
	matches := criticalHitRuleRegExp.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	if len(matches) < 3 {
		return false, event.Empty()
	}
	actor := matches[1]
	if actor != ctx.CharacterName {
		return false, event.Empty()
	}
	damage, err := strconv.ParseInt(matches[2], 10, 64)
	if err != nil {
		return false, event.Empty()
	}

	return true, event.Event{Type: event.TypeCriticalHit, Actor: actor, Amount: int64(damage)}
}
