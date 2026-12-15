package main

import (
	"log"

	"github.com/11ximi/lite-app-template/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
