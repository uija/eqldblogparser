package parser

import (
	"bufio"
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"github.com/uija/eqldblogparser/internal/event"
	"github.com/uija/eqldblogparser/internal/storage"
)

const eqTimestampLayout = "Mon Jan 02 15:04:05 2006"

type Rule interface {
	Name() string
	Parse(line string, ctx *event.Context) (bool, event.Event)
}

type Parser struct {
	Db      *sql.DB
	Context *event.Context
	Rules   []Rule

	LastTimeStamp    time.Time
	LastTimeSequence int
}

func Create(db *sql.DB) *Parser {
	parser := &Parser{
		Db:               db,
		Rules:            make([]Rule, 0),
		Context:          &event.Context{CurrentLevel: 1},
		LastTimeStamp:    time.Time{},
		LastTimeSequence: 0,
	}
	prepareRules(parser)
	return parser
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
func (p *Parser) PrepareNewParse() {
	p.LastTimeSequence = 0
	p.LastTimeStamp = time.Time{}

	lt, ls, err := storage.GetLastRowTimeAndSequence(p.Db, p.Context.CharacterName, p.Context.ServerName)
	if err != nil {
		log.Printf("Unable to determine last rows timestamp and sequence. %v", err)
		return
	}
	p.LastTimeSequence = ls
	p.LastTimeStamp = lt
}
func (p *Parser) ParseFile(filepath string) error {
	p.ParseFileName(filepath)
	file, err := os.OpenFile(filepath, os.O_RDONLY, 0755)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := 0
	created := 0

	p.PrepareNewParse()
	tx, err := p.Db.Begin()
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	// skip the last timestamp handled
	SkipTimestamp := p.LastTimeStamp

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || line[0] != '[' {
			continue
		}
		ok, timestamp := p.ExtractTime(line)
		if (!p.LastTimeStamp.IsZero() && p.LastTimeStamp.After(timestamp)) || !timestamp.After(SkipTimestamp) {
			continue
		}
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
				if event.Timestamp.Equal(p.LastTimeStamp) {
					p.LastTimeSequence++
					event.Sequence = p.LastTimeSequence
				} else {
					p.LastTimeStamp = event.Timestamp
					p.LastTimeSequence = 0
				}
				if err := storage.InsertEvent(tx, event); err != nil {
					return err
				}
				created++
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	log.Printf("Parsed %d lines of log. Extracted %d events.", lines, created)
	return nil
}
func (p *Parser) HandleLine(line string) (event.Event, bool, error) {
	for _, r := range p.Rules {
		if success, event := r.Parse(line, p.Context); success {
			event.Context = p.Context.Clone()
			return event, success, nil
		}
	}
	//log.Println(line)
	return event.Event{}, false, nil
}
