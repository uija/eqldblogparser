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
	ContextFunc      func(ctx *event.Context, data map[string]any)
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
func (r *BasicRegexpRule) AddContextFunc(cfunc func(ctx *event.Context, data map[string]any)) *BasicRegexpRule {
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
func (r *BasicRegexpRule) Parse(line string, ctx *event.Context) (bool, event.Event) {
	if r.RegExpression == nil {
		return false, event.Empty()
	}
	if len(r.Fields) == 0 {
		return false, event.Empty()
	}
	matches := r.RegExpression.FindStringSubmatch(line)
	if matches == nil {
		return false, event.Empty()
	}
	data := make(map[string]any)
	for _, field := range r.Fields {
		if len(matches) > field.Index {
			strvalue := strings.TrimSpace(matches[field.Index])
			if field.ValidationFunc != nil && !field.ValidationFunc(strvalue) {
				return false, event.Empty()
			}
			switch field.Type {
			case "string":
				data[field.Name] = strvalue
			case "int":
				intval, err := strconv.Atoi(strvalue)
				if err != nil {
					return false, event.Empty()
				}
				data[field.Name] = intval
			case "money":
				data[field.Name] = ConvertMoneyStringToCopper(strvalue)
			default:
				log.Printf("Unknown type %s in %s", field.Type, field.Name)
				return false, event.Empty()
			}
		} else {
			log.Printf("Index for %s is missing.", field.Name)
			return false, event.Empty()
		}
	}

	if r.UseLastCastSpell && ctx.LastCastSpell != "" {
		data["spell"] = ctx.LastCastSpell
	}

	if r.ContextFunc != nil {
		r.ContextFunc(ctx, data)
	}

	e := event.Create(r.Type, data)
	return true, e
}
func ConvertMoneyStringToCopper(str string) uint64 {
	matches := moneyPartRegexp.FindAllStringSubmatch(strings.ToLower(str), -1)
	if len(matches) == 0 {
		return 0
	}

	var total uint64
	for _, match := range matches {
		amount, err := strconv.ParseUint(match[1], 10, 64)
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
