package rules

import (
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/uija/eqldblogparser/internal/event"
)

var moneyPartRegexp = regexp.MustCompile(`(\d+)\s+(platinum|gold|silver|copper)`)

type FieldDefinition struct {
	Index          int
	Name           string
	Type           string
	ValidationFunc func(value string) bool
}

type BasicRegexpRule struct {
	RegExpression    *regexp.Regexp
	Type             event.Type
	Fields           []FieldDefinition
	ContextFunc      func(ctx *event.Context, e *event.Event)
	UseLastCastSpell bool
}

func CreateBasicRegexpRule(Type event.Type, RegExp string) *BasicRegexpRule {
	exp := regexp.MustCompile(RegExp)
	return &BasicRegexpRule{
		RegExpression:    exp,
		Type:             Type,
		Fields:           make([]FieldDefinition, 0),
		UseLastCastSpell: false,
	}
}
func (r *BasicRegexpRule) AddField(Index int, Name string, Type string) *BasicRegexpRule {
	r.Fields = append(r.Fields, FieldDefinition{Index: Index, Name: Name, Type: Type})
	return r
}
func (r *BasicRegexpRule) AddValidatedField(Index int, Name string, Type string, ValidationFunc func(value string) bool) *BasicRegexpRule {
	r.Fields = append(r.Fields, FieldDefinition{Index: Index, Name: Name, Type: Type, ValidationFunc: ValidationFunc})
	return r
}
func (r *BasicRegexpRule) AddContextFunc(cfunc func(ctx *event.Context, e *event.Event)) *BasicRegexpRule {
	r.ContextFunc = cfunc
	return r
}
func (r *BasicRegexpRule) AddLastCastSpell() *BasicRegexpRule {
	r.UseLastCastSpell = true
	return r
}
func (r *BasicRegexpRule) Name() string {
	return string(r.Type)
}
func convertValueByType(raw string, fieldtype string) (any, bool) {
	switch fieldtype {
	case "int":
		intval, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return raw, false
		}
		return intval, true
	case "money":
		return ConvertMoneyStringToCopper(raw), true
	case "string":
		return raw, true
	default:
		log.Printf("Unknown fieldtype. %s", fieldtype)
		return raw, false
	}
}
func (r *BasicRegexpRule) Parse(line string, ctx *event.Context) (bool, event.Event) {
	if r.RegExpression == nil {
		return false, event.Empty()
	}
	matches := r.RegExpression.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	e := event.Event{Type: r.Type}

	for _, field := range r.Fields {
		if len(matches) > field.Index {
			strvalue := strings.TrimSpace(matches[field.Index])
			if field.ValidationFunc != nil && !field.ValidationFunc(strvalue) {
				return false, event.Empty()
			}
			value, ok := convertValueByType(strvalue, field.Type)
			if !ok {
				return false, event.Empty()
			}
			switch field.Name {
			case "actor":
				e.Actor = value.(string)
			case "target":
				e.Target = value.(string)
			case "action":
				e.Action = value.(string)
			case "amount":
				e.Amount = value.(int64)
			default:
				if e.Payload == nil {
					e.Payload = make(map[string]any)
				}
				e.Payload[field.Name] = value
			}
		} else {
			log.Printf("Index for %s is missing.", field.Name)
			return false, event.Empty()
		}
	}

	if r.UseLastCastSpell && ctx.LastCastSpell != "" {
		e.Action = ctx.LastCastSpell
	}

	if r.ContextFunc != nil {
		r.ContextFunc(ctx, &e)
	}

	return true, e
}
func ConvertMoneyStringToCopper(str string) int64 {
	matches := moneyPartRegexp.FindAllStringSubmatch(strings.ToLower(str), -1)
	if len(matches) == 0 {
		return 0
	}

	var total int64
	for _, match := range matches {
		amount, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			continue
		}

		switch match[2] {
		case "platinum":
			total += amount * 1_000_000
		case "gold":
			total += amount * 10_000
		case "silver":
			total += amount * 100
		case "copper":
			total += amount
		}
	}

	return total
}
