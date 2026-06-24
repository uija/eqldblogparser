package main

import (
	"log"

	"github.com/uija/eqldblogparser/internal/tray"
)

func main() {
	tray := tray.Create()
	if err := tray.Run(); err != nil {
		log.Fatalf("Unable to run Systemtray. %v", err)
	}
}
