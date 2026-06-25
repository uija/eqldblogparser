package parser

import (
	"bufio"
	"log"
	"os"
	"strings"
	"time"

	"github.com/uija/eqldblogparser/internal/event"
	"github.com/uija/eqldblogparser/internal/parser/rules"
)

const eqTimestampLayout = "Mon Jan 02 15:04:05 2006"

type Rule interface {
	Name() string
	Parse(line string, ctx *event.Context) (bool, event.Event)
}

type Parser struct {
	Context *event.Context
	Rules   []Rule
	Events  []event.Event
}

func Create() *Parser {
	parser := Parser{
		Rules:   make([]Rule, 0),
		Events:  make([]event.Event, 0),
		Context: &event.Context{},
	}
	parser.Rules = append(parser.Rules, rules.CreateZoneEnteredRule())
	parser.Rules = append(parser.Rules, rules.CreateHealingReceivedRule())
	parser.Rules = append(parser.Rules, rules.CreateDamageDoneRule())
	return &parser
}
func (p *Parser) ExtractTime(line string) (bool, time.Time) {
	if len(line) < 27 || line[0] != '[' {
		return false, time.Time{}
	}
	end := strings.IndexByte(line, ']')
	if end == -1 {
		return false, time.Time{}
	}
	ts := line[1:end]
	t, err := time.Parse(eqTimestampLayout, ts)
	if err != nil {
		log.Printf("Unable to parse timestamp. %v", err)
		return false, time.Time{}
	}
	return true, t
}
func (p *Parser) ParseFileName(filepath string) {
	log.Printf("Filepath: %s", filepath)
	start := strings.Index(filepath, "eqlog_")
	if start == -1 {
		return
	}
	data := filepath[start+6:]
	end := strings.IndexByte(data, '.')
	if end == -1 {
		return
	}
	data = data[:end]
	values := strings.Split(data, "_")
	p.Context.CharacterName = values[0]
	p.Context.ServerName = values[1]
}
func (p *Parser) ParseFile(filepath string) error {
	p.Events = make([]event.Event, 0)
	p.ParseFileName(filepath)
	file, err := os.OpenFile(filepath, os.O_RDONLY, 0755)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := 0
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || line[0] != '[' {
			continue
		}
		ok, timestamp := p.ExtractTime(line)
		end := strings.IndexByte(line, ']')
		line = strings.TrimSpace(line[end+1:])
		if ok {
			lines++
			event, ok, err := p.HandleLine(line)
			if err != nil {
				return err
			}
			if ok {
				event.Timestamp = timestamp
				p.Events = append(p.Events, event)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	log.Printf("Parsed %d lines of log. Extracted %d events.", lines, len(p.Events))
	return nil
}
func (p *Parser) HandleLine(line string) (event.Event, bool, error) {
	for _, r := range p.Rules {
		if success, event := r.Parse(line, p.Context); success {
			event.Context = p.Context.Clone()
			return event, success, nil
		}
	}
	return event.Event{}, false, nil
}
