package main

import (
	"log"

	"github.com/11ximi/Lite-App-Template/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
