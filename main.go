package main

import (
	"database/sql"
	"log"

	_ "github.com/glebarez/go-sqlite"
	"github.com/uija/eqldblogparser/internal/parser"
	"github.com/uija/eqldblogparser/internal/storage"
)

func main() {

	db, err := sql.Open("sqlite", "./eqldblog.sqlite?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Unable to open sqlite file. %v", err)
	}
	storage.Initialize(db)

	p := parser.Create(db)
	err = p.ParseFile("../testdata/eqlog_Tyara_thj.txt")
	if err != nil {
		log.Printf("Unable to parse file. %v", err)
	}
	/*
		tray := tray.Create(db)
		if err := tray.Run(); err != nil {
			log.Fatalf("Unable to run Systemtray. %v", err)
		}
	*/
}
