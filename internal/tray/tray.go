package tray

import (
	"database/sql"
	"log"
	"os"

	"github.com/gogpu/systray"
	"github.com/uija/eqldblogparser/internal/event"
	"github.com/uija/eqldblogparser/internal/parser"
)

type Tray struct {
	Db         *sql.DB
	systemTray *systray.SystemTray
}

func PrintZoneStats(events []event.Event) {
	zones := make(map[string]int)
	for _, e := range events {
		if e.Type == event.TypeZoneEntered {
			if zone, ok := e.Payload["zone"].(string); ok {
				if num, ok := zones[zone]; ok {
					zones[zone] = num + 1
				} else {
					zones[zone] = 1
				}
			}
		}
	}
	for name, count := range zones {
		log.Printf("You entered %s %d times.", name, count)

	}
}

func Create(db *sql.DB) *Tray {
	t := Tray{Db: db}
	t.systemTray = systray.New()
	menu := systray.NewMenu()
	menu.Add("Hello", func() { log.Println("Hello World") })
	menu.Add("Parse", func() {
		p := parser.Create(t.Db)
		go func() {
			err := p.ParseFile("../testdata/eqlog_Tyara_thj.txt")
			if err != nil {
				log.Printf("Unable to parse file. %v", err)
			}
		}()
	})
	menu.AddSeparator()
	menu.Add("Quit", func() {
		t.systemTray.Remove()
		os.Exit(0)
	})
	t.systemTray.SetTooltip("EQLDb Log Parser")
	t.systemTray.SetMenu(menu)
	t.systemTray.OnDoubleClick(func() {
		log.Printf("Tray double clícked")
	})
	return &t
}
func (t *Tray) Run() error {
	t.systemTray.Show()
	if err := t.systemTray.Run(); err != nil {
		return err
	}
	return nil
}
