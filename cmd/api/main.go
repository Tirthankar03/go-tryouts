package main

import (
	"log"

	"github.com/Tirthakar03/social-go/internal/env"
)

// boot up dependencies, configuration
func main() {

	cfg := config{
		addr: env.GetString("ADDR", ":3000"),
	}

	app := &application{
		config: cfg,
	}

	mux := app.mount()

	log.Fatal(app.run(mux))
}
