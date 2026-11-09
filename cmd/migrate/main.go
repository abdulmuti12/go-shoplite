package main

import (
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/database"
	"log"
)

func main() {
	cfg, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	db, e := database.Open(cfg.DSN)
	if e != nil {
		log.Fatal(e)
	}
	if e = database.MigrateUp(db, "migrations"); e != nil {
		log.Fatal(e)
	}
	log.Print("migrations applied")
}
