package rules

import (
	"regexp"
	"strings"

	"github.com/uija/eqldblogparser/internal/event"
)

var zoneEnteredRex = regexp.MustCompile(`^You have entered (.+)\.$`)

type ZoneEntered struct {
}

func CreateZoneEnteredRule() *ZoneEntered {
	return &ZoneEntered{}
}
func (r *ZoneEntered) Name() string {
	return "Enter Zone"
}
func (r *ZoneEntered) Parse(line string, ctx *event.Context) (bool, event.Event) {
	matches := zoneEnteredRex.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	zone := strings.TrimSpace(matches[1])
	if zone == "" {
		return false, event.Empty()
	}
	ctx.CurrentZone = zone
	e := event.Create(event.TypeZoneEntered, map[string]any{"zone": zone})
	return true, e
}
