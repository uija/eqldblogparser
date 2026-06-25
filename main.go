package main

import (
	"log"

	"github.com/uija/eqldblogparser/internal/parser"
)

func main() {

	p := parser.Create()
	err := p.ParseFile("../testdata/eqlog_Tyara_thj.txt")
	if err != nil {
		log.Printf("Unable to parse file. %v", err)
	}
	/*
		tray := tray.Create()
		if err := tray.Run(); err != nil {
			log.Fatalf("Unable to run Systemtray. %v", err)
		}
	*/
}
