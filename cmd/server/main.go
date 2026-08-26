package main

import (
	"log"
)

func main() {
	cfg := LoadConfig()
	app, err := NewApp(cfg)
	if err != nil {
		log.Fatalf("shipengine: %v", err)
	}
	if err := app.Run(); err != nil {
		log.Fatalf("shipengine: %v", err)
	}
}
